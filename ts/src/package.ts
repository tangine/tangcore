import { basename, dirname, extname, resolve } from "node:path";
import ts from "typescript";
import { parseUsage } from "tangine";
import { CodeDuplicate, CodeFuncsEntry, CodeFuncsLiteral, CodeFuncsUsage, CodeIO, CodeUnregistered } from "./codes.js";
import { newDiagnostic, type Diagnostic, type Pos } from "./diagnostic.js";
import { ioRoute, isIOImport } from "./names.js";
import { constKind, constString, nodePos, typeKey, type Kind, type SourceFile, type TopFunc } from "./source.js";

/** PackageImport is one import of a package: the specifier, where it is, and the package Path it names (relative imports). */
export interface PackageImport {
  spec: string;
  path: string;
  pos: Pos;
}

/** Package is one checked folder: its Path and its imports, for the database chain (TSV-012). */
export interface Package {
  path: string;
  dir: string;
  imports: PackageImport[];
}

/**
 * pkgBuilder runs the function contract rules over the parsed files of one
 * folder (dir, absolute; path is its Path in messages).
 */
class PkgBuilder {
  diags: Diagnostic[] = [];
  /** registered holds the Funcs keys read; known is false when some key could not be read. */
  registered = new Set<string>();

  constructor(
    readonly path: string,
    readonly dir: string,
    readonly files: SourceFile[],
  ) {}

  add(at: Pos, code: string, message: string): void {
    this.diags.push(newDiagnostic(at, code, message));
  }

  /**
   * duplicates reports TSV-006 at every top-level name declared again: in
   * its own file (any name), or, for an exported name, in another file of
   * the folder (the first declaration is kept). Each file is its own
   * module scope, so unexported names may repeat across files.
   */
  duplicates(): void {
    const exported = new Map<string, Pos>();
    for (const f of this.files) {
      const local = new Map<string, Pos>();
      for (const n of f.topNames) {
        const first = local.get(n.name) ?? (n.exported ? exported.get(n.name) : undefined);
        if (first) {
          this.add(n.pos, CodeDuplicate, `${n.name} is declared again in ${this.path}; first declared at ${first.file}:${first.line}:${first.col}`);
          continue;
        }
        local.set(n.name, n.pos);
        if (n.exported) exported.set(n.name, n.pos);
      }
    }
  }

  /** io reports TSV-011 at every import of f that does I/O (isIOImport). */
  io(f: SourceFile): void {
    for (const imp of f.imports) {
      if (isIOImport(imp.spec)) {
        this.add(imp.pos, CodeIO, `${this.path} imports ${JSON.stringify(imp.spec)}, which does database, network, process or file I/O; ${ioRoute}`);
      }
    }
  }

  /**
   * readFuncs reads the first top-level Funcs variable of the folder entry
   * by entry (TSV-007, TSV-008, TSV-009). A folder without Funcs registers
   * nothing. The result is whether every registered name is known.
   */
  readFuncs(): boolean {
    const f = this.files.find((x) => x.funcsVar);
    if (!f) return true;
    const v = f.funcsVar!;
    const lit = v.initializer;
    if (typeKey(f, v.type) !== "tangine.Registry" || !lit || !ts.isObjectLiteralExpression(lit)) {
      this.add(nodePos(f.path, f.sf, v.name), CodeFuncsLiteral,
        `Funcs in ${this.path} is not initialized with a Registry object literal (export const Funcs: Registry = {...}), so its entries cannot be read`);
      return false;
    }
    let known = true;
    for (const el of lit.properties) known = this.funcsElement(f, el) && known;
    return known;
  }

  /** funcsElement reads one property of the Funcs literal; false when its name cannot be read. */
  funcsElement(f: SourceFile, el: ts.ObjectLiteralElementLike): boolean {
    let name: string | undefined;
    let value: ts.Expression | undefined;
    if (ts.isPropertyAssignment(el) && (ts.isIdentifier(el.name) || ts.isStringLiteral(el.name) || ts.isNoSubstitutionTemplateLiteral(el.name))) {
      name = el.name.text;
      value = el.initializer;
    } else if (ts.isShorthandPropertyAssignment(el)) {
      name = el.name.text;
      value = el.name;
    }
    if (name === undefined || value === undefined) {
      this.add(nodePos(f.path, f.sf, el), CodeFuncsLiteral,
        `Funcs entry in ${this.path} is not keyed by a name or a string literal (Name: { fn: Name, kind: FuncKind.Rule, usage: ... })`);
      return false;
    }
    const at = nodePos(f.path, f.sf, el.name!);
    this.registered.add(name);
    const raw = readEntry(f, value);
    if (typeof raw === "string") {
      this.add(at, CodeFuncsLiteral, `Funcs entry ${name} ${raw}`);
      return true;
    }
    this.entry(f, name, at, raw);
    return true;
  }

  /** entry judges the readable entry name: its fn (TSV-008) and its usage (TSV-009). */
  entry(f: SourceFile, name: string, at: Pos, raw: RawEntry): void {
    const [kind, why] = this.entryKind(f, name, raw.fn);
    if (why) this.add(at, CodeFuncsEntry, `Funcs entry ${name} ${why}`);
    else if (kind !== raw.kind) this.add(at, CodeFuncsEntry, `Funcs entry ${name} has kind ${kindName(raw.kind)}, but its fn ${name} is a ${kind} function`);
    const bad = usageError(raw.usage, kind ?? raw.kind);
    if (bad) this.add(at, CodeFuncsUsage, `Funcs entry ${name} has an invalid usage: ${bad}`);
  }

  /**
   * entryKind gives the kind of the function fn names, or why fn is not an
   * exported rule or do function of this folder. fn must be the name of a
   * function declared in the Funcs file or imported into it from a file of
   * the same folder, and equal to the key.
   */
  entryKind(f: SourceFile, name: string, fn: ts.Expression | undefined): [Kind | undefined, string] {
    if (!fn) return [undefined, "has no fn"];
    if (!ts.isIdentifier(fn)) return [undefined, "has an fn that is not the name of a function of this package"];
    if (fn.text !== name) return [undefined, `has fn ${fn.text}; the key must be the function name`];
    const top = this.resolve(f, fn.text);
    if (typeof top === "string") return [undefined, top];
    if (!top.exported) return [undefined, `has fn ${fn.text}, which is not exported`];
    if (!top.kind) return [undefined, `has fn ${fn.text}, which ${top.reason}`];
    return [top.kind, ""];
  }

  /** resolve finds the function the name local of f stands for in this folder, or why there is none. */
  resolve(f: SourceFile, local: string): TopFunc | string {
    const own = f.funcs.get(local);
    if (own) return own;
    const notDeclared = `has fn ${local}, which is not a function declared in this package`;
    const imp = f.named.get(local);
    if (!imp || !imp.spec.startsWith(".")) return notDeclared;
    const target = resolve(dirname(f.path), imp.spec);
    if (dirname(target) !== this.dir) return notDeclared;
    const stem = basename(target, extname(target));
    const file = this.files.find((x) => basename(x.path, ".ts") === stem);
    const top = file?.funcs.get(imp.orig);
    if (!top) return notDeclared;
    if (imp.orig !== local) return `has fn ${local}, which is the function ${imp.orig}; the key must be the function name`;
    return top;
  }

  /**
   * unregistered reports TSV-010 at every exported rule or do function whose
   * name is not a Funcs key, once per name (a name declared again is TSV-006).
   */
  unregistered(): void {
    const seen = new Set<string>();
    for (const f of this.files) {
      for (const fn of f.funcs.values()) {
        if (!fn.kind || !fn.exported || this.registered.has(fn.name) || seen.has(fn.name)) continue;
        seen.add(fn.name);
        this.add(fn.pos, CodeUnregistered, `exported ${fn.kind} function ${fn.name} is not in Funcs of ${this.path}; TANGDOWN calls only the functions registered there`);
      }
    }
  }
}

/** RawEntry is a readable FuncEntry literal: its fn expression, its kind and its usage text. */
interface RawEntry {
  fn?: ts.Expression;
  kind: Kind;
  usage: string;
}

function kindName(k: Kind): string {
  return k === "rule" ? "FuncKind.Rule" : "FuncKind.Do";
}

const entryShape = "{ fn: Name, kind: FuncKind.Rule | FuncKind.Do, usage: ... }";

/**
 * readEntry reads the value v of a Funcs entry: an object literal with the
 * properties fn, kind (FuncKind.Rule or FuncKind.Do, or a top-level const
 * bound to one) and usage (a string literal, or a top-level const bound to
 * one). The result is the entry, or why it cannot be read, to follow
 * "Funcs entry <name>" in a TSV-007 message.
 */
function readEntry(f: SourceFile, v: ts.Expression): RawEntry | string {
  if (!ts.isObjectLiteralExpression(v)) return `is not a FuncEntry literal ${entryShape}`;
  let fn: ts.Expression | undefined;
  let kind: Kind | undefined;
  let usage = "";
  let hasKind = false;
  for (const el of v.properties) {
    let key: string | undefined;
    let value: ts.Expression | undefined;
    if (ts.isPropertyAssignment(el) && (ts.isIdentifier(el.name) || ts.isStringLiteral(el.name))) {
      key = el.name.text;
      value = el.initializer;
    } else if (ts.isShorthandPropertyAssignment(el)) {
      key = el.name.text;
      value = el.name;
    }
    if (key === undefined || value === undefined) return `is not a keyed FuncEntry literal ${entryShape}`;
    switch (key) {
      case "fn":
        fn = value;
        break;
      case "kind":
        hasKind = true;
        kind = constKind(f, value);
        if (!kind) return "has a kind that is not FuncKind.Rule or FuncKind.Do";
        break;
      case "usage": {
        const s = constString(f, value);
        if (s === undefined) return "has a usage that is not a string literal";
        usage = s;
        break;
      }
      default:
        return `has the unknown field ${key}; a FuncEntry has fn, kind and usage`;
    }
  }
  if (!hasKind) return "has no kind";
  return { fn, kind: kind!, usage };
}

/** usageError checks usage with tangine's parseUsage: the error, "a rule has no out:" for a rule with out:, or "" when valid. */
function usageError(usage: string, kind: Kind): string {
  try {
    const u = parseUsage(usage);
    return kind === "rule" && (u.out?.length ?? 0) > 0 ? "a rule has no out:" : "";
  } catch (e) {
    return (e as Error).message;
  }
}

/**
 * checkPackage runs the function contract over the parsed files of folder
 * dir (absolute) whose Path is path: duplicate names (TSV-006), the Funcs
 * registry (TSV-007 … TSV-010) and, for custom code, I/O imports
 * (TSV-011). Relative imports name the folder they point to (pathOf).
 */
export function checkPackage(path: string, dir: string, files: SourceFile[], custom: boolean, pathOf: (dir: string) => string): [Package, Diagnostic[]] {
  const b = new PkgBuilder(path, dir, files);
  b.duplicates();
  if (b.readFuncs()) b.unregistered();
  if (custom) for (const f of files) b.io(f);
  const imports: PackageImport[] = [];
  for (const f of files) {
    for (const imp of f.imports) {
      if (!imp.spec.startsWith(".")) {
        imports.push({ spec: imp.spec, path: imp.spec, pos: imp.pos });
        continue;
      }
      const target = pathOf(dirname(resolve(dirname(f.path), imp.spec)));
      if (target !== path) imports.push({ spec: imp.spec, path: target, pos: imp.pos });
    }
  }
  return [{ path, dir, imports }, b.diags];
}

