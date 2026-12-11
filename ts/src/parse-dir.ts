import { readdirSync, readFileSync } from "node:fs";
import { dirname, join, posix, relative, resolve, sep } from "node:path";
import { CodeDBContract, CodeDBImport, CodeRead, CodeSyntax } from "./codes.js";
import { newDiagnostic, offsetPos, sortDiagnostics, type Diagnostic } from "./diagnostic.js";
import { dbContractSigns, dbRoute, isDBImport } from "./names.js";
import { checkPackage, type Package } from "./package.js";
import { offsetIn, parseSource, readSource, type SourceFile } from "./source.js";
import ts from "typescript";

/** tangostdName is the package.json name that makes the target std. */
export const tangostdName = "tangostd";

/**
 * Target is what parseDir learned about its PATH: std when the nearest
 * package.json at or above it is named tangostd; name and nameDir are that
 * package.json's name ("" when none) and folder.
 */
export interface Target {
  std: boolean;
  name: string;
  nameDir: string;
  root: string;
}

/** findManifest walks up from the absolute folder dir to the nearest package.json and returns its name and folder; "" when none or nameless. */
export function findManifest(dir: string): [string, string] {
  for (;;) {
    let text: string | undefined;
    try {
      text = readFileSync(join(dir, "package.json"), "utf8");
    } catch {
      text = undefined;
    }
    if (text !== undefined) {
      try {
        const name = (JSON.parse(text) as { name?: unknown }).name;
        return [typeof name === "string" ? name : "", dir];
      } catch {
        return ["", dir];
      }
    }
    const parent = dirname(dir);
    if (parent === dir) return ["", ""];
    dir = parent;
  }
}

/** newTarget reads the target of the folder path. */
export function newTarget(path: string): Target {
  const root = resolve(path);
  const [name, nameDir] = findManifest(root);
  return { std: name === tangostdName, name, nameDir, root };
}

function slash(p: string): string {
  return p.split(sep).join("/");
}

/** pkgPath gives the Path of the absolute folder dir: package name + folder below the package.json, else the folder below PATH ("." for PATH). */
export function pkgPath(t: Target, dir: string): string {
  return t.name ? posix.join(t.name, slash(relative(t.nameDir, dir))) : posix.join(".", slash(relative(t.root, dir)));
}

/** isSourceFile reports whether name is a .ts file the checker reads: not a declaration file, not a test. */
export function isSourceFile(name: string): boolean {
  return name.endsWith(".ts") && !name.endsWith(".d.ts") && !name.endsWith(".test.ts");
}

/** interfaceFile is the contract file of a tangostd package (TSV-013). */
const interfaceFile = "interface.yaml";

interface Walk {
  t: Target;
  packages: Package[];
  diags: Diagnostic[];
}

/**
 * readDir reads folder dir (as written below PATH). Hidden entries and
 * node_modules are ignored; sub-folders are read in turn. The folder's own
 * non-test .ts files (isSourceFile) make its package. In the std target an
 * interface.yaml is read for a database contract (TSV-013). A folder or
 * file that cannot be read is TSP-001; a file with syntax errors gives
 * them (TSP-002) and is left out.
 */
function readDir(w: Walk, dir: string): void {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch (e) {
    w.diags.push(newDiagnostic({ file: dir, line: 0, col: 0 }, CodeRead, (e as Error).message));
    return;
  }
  entries.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
  const files: SourceFile[] = [];
  let hasSource = false;
  for (const e of entries) {
    const p = join(dir, e.name);
    if (e.name.startsWith(".") || e.name === "node_modules") continue;
    if (e.isDirectory()) {
      readDir(w, p);
    } else if (isSourceFile(e.name)) {
      hasSource = true;
      const f = readSourceFile(w, p);
      if (f) files.push(f);
    } else if (w.t.std && e.name === interfaceFile) {
      w.diags.push(...dbContract(p));
    }
  }
  if (!hasSource) return;
  const abs = resolve(dir);
  const [pkg, diags] = checkPackage(pkgPath(w.t, abs), abs, files, !w.t.std, (d) => pkgPath(w.t, d));
  w.packages.push(pkg);
  w.diags.push(...diags);
}

function readSourceFile(w: Walk, p: string): SourceFile | undefined {
  let text: string;
  try {
    text = readFileSync(p, "utf8");
  } catch (e) {
    w.diags.push(newDiagnostic({ file: p, line: 0, col: 0 }, CodeRead, (e as Error).message));
    return undefined;
  }
  const [sf, errs] = parseSource(p, text);
  for (const d of errs) {
    w.diags.push(newDiagnostic(offsetIn(p, sf, d.start), CodeSyntax, ts.flattenDiagnosticMessageText(d.messageText, "\n")));
  }
  return errs.length > 0 ? undefined : readSource(p, text, sf);
}

/** dbContract reads the interface.yaml at p and reports TSV-013 once for every sign it shows, at the first match. */
export function dbContract(p: string): Diagnostic[] {
  let text: string;
  try {
    text = readFileSync(p, "utf8");
  } catch (e) {
    return [newDiagnostic({ file: p, line: 0, col: 0 }, CodeRead, (e as Error).message)];
  }
  const out: Diagnostic[] = [];
  for (const sign of dbContractSigns) {
    const m = sign.re.exec(text);
    if (!m) continue;
    out.push(newDiagnostic(offsetPos(p, text, m.index), CodeDBContract,
      `interface.yaml declares ${sign.reason}, making an injected store a database; ${dbRoute}`));
  }
  return out;
}

/** dbImportChain returns the chain from the package Path pkg to the first database package it reaches through packages read in the same run; null when none. */
function dbImportChain(pkg: string, imports: Map<string, string[]>, seen: Set<string>): string[] | null {
  if (seen.has(pkg)) return null;
  seen.add(pkg);
  for (const imp of imports.get(pkg) ?? []) {
    if (isDBImport(imp)) return [pkg, imp];
    if (!imports.has(imp)) continue;
    const chain = dbImportChain(imp, imports, seen);
    if (chain) return [pkg, ...chain];
  }
  return null;
}

/** dbImportDiags reports TSV-012 at every import of pkgs that is a database package or reaches one through packages read in the same run. */
export function dbImportDiags(pkgs: Package[]): Diagnostic[] {
  const imports = new Map<string, string[]>();
  for (const p of pkgs) imports.set(p.path, [...(imports.get(p.path) ?? []), ...p.imports.map((i) => i.path)]);
  const out: Diagnostic[] = [];
  for (const p of pkgs) {
    for (const imp of p.imports) {
      let chain = [p.path, imp.path];
      if (imports.has(imp.path) && !isDBImport(imp.path)) chain = [p.path, ...(dbImportChain(imp.path, imports, new Set()) ?? [imp.path])];
      if (!isDBImport(chain[chain.length - 1])) continue;
      out.push(newDiagnostic(imp.pos, CodeDBImport,
        `${p.path} imports ${JSON.stringify(imp.spec)}, which accesses a database (${chain.join(" → ")}); ${dbRoute}`));
    }
  }
  return out;
}

/**
 * parseDir checks the TypeScript host functions (rule and do) under path,
 * a folder read recursively: every folder with non-test .ts files is a
 * package and gets the function contract rules. When the nearest
 * package.json above path is named tangostd the target is std (no database
 * access: TSV-012, TSV-013); otherwise it is custom (no I/O: TSV-011).
 * Diagnostics are sorted by position.
 */
export function parseDir(path: string): Diagnostic[] {
  const w: Walk = { t: newTarget(path), packages: [], diags: [] };
  readDir(w, path);
  if (w.t.std) w.diags.push(...dbImportDiags(w.packages));
  return sortDiagnostics(w.diags);
}
