import ts from "typescript";
import type { Pos } from "./diagnostic.js";

/** Kind is the kind a function signature gives: a rule judges, a do executes. */
export type Kind = "rule" | "do";

/** ImportRef is one module specifier a file imports, at its string literal. */
export interface ImportRef {
  spec: string;
  pos: Pos;
}

/** TopName is a top-level value name of a file (function, class, variable, enum). */
export interface TopName {
  name: string;
  exported: boolean;
  pos: Pos;
}

/**
 * TopFunc is a top-level function declaration with a body. kind is the
 * kind its signature gives (hostShape); without one, reason says why, to
 * follow "Fn <name>" in a TSV-008 message.
 */
export interface TopFunc {
  name: string;
  exported: boolean;
  kind?: Kind;
  reason: string;
  pos: Pos;
}

/** NamedImport is a name a file imports from another module: import { orig as local } from "spec". */
export interface NamedImport {
  spec: string;
  orig: string;
}

/**
 * SourceFile is one parsed .ts file with the facts the package rules read.
 * tangineNames maps a local name to the tangine export it imports;
 * tangineSpaces holds the local names of import * as q from "tangine".
 */
export interface SourceFile {
  path: string;
  text: string;
  sf: ts.SourceFile;
  imports: ImportRef[];
  named: Map<string, NamedImport>;
  tangineNames: Map<string, string>;
  tangineSpaces: Set<string>;
  topNames: TopName[];
  funcs: Map<string, TopFunc>;
  consts: Map<string, ts.Expression>;
  funcsVar?: ts.VariableDeclaration;
}

/** tangineModule is the module specifier of the tangine TypeScript port. */
export const tangineModule = "tangine";

/** parseSource parses text (file path) with the TypeScript compiler API; the second result lists its syntax errors. */
export function parseSource(path: string, text: string): [ts.SourceFile, ts.DiagnosticWithLocation[]] {
  const sf = ts.createSourceFile(path, text, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS);
  const host: ts.CompilerHost = {
    getSourceFile: (name) => (name === path ? sf : undefined),
    getDefaultLibFileName: () => "lib.d.ts",
    writeFile: () => {},
    getCurrentDirectory: () => "",
    getCanonicalFileName: (name) => name,
    useCaseSensitiveFileNames: () => true,
    getNewLine: () => "\n",
    fileExists: (name) => name === path,
    readFile: () => undefined,
  };
  const program = ts.createProgram({ rootNames: [path], options: { noLib: true, noResolve: true, types: [] }, host });
  return [sf, [...program.getSyntacticDiagnostics(sf)]];
}

/** nodePos gives the position of the start of node in file. */
export function nodePos(file: string, sf: ts.SourceFile, node: ts.Node): Pos {
  return offsetIn(file, sf, node.getStart(sf));
}

/** offsetIn gives the 1-based line and byte column of the offset off of sf (file). */
export function offsetIn(file: string, sf: ts.SourceFile, off: number): Pos {
  const { line } = sf.getLineAndCharacterOfPosition(off);
  const start = sf.getLineStarts()[line];
  return { file, line: line + 1, col: Buffer.byteLength(sf.text.slice(start, off), "utf8") + 1 };
}

function hasExport(node: ts.Node): boolean {
  return (ts.getCombinedModifierFlags(node as ts.Declaration) & ts.ModifierFlags.Export) !== 0;
}

function isDeclare(node: ts.Node): boolean {
  return (ts.getCombinedModifierFlags(node as ts.Declaration) & ts.ModifierFlags.Ambient) !== 0;
}

function bindingNames(name: ts.BindingName, out: ts.Identifier[]): void {
  if (ts.isIdentifier(name)) {
    out.push(name);
    return;
  }
  for (const el of name.elements) {
    if (!ts.isOmittedExpression(el)) bindingNames(el.name, out);
  }
}

function stringOf(e: ts.Expression | undefined): string | undefined {
  return e && (ts.isStringLiteral(e) || ts.isNoSubstitutionTemplateLiteral(e)) ? e.text : undefined;
}

/** readSource collects the facts of the parsed file sf (file path, source text). */
export function readSource(path: string, text: string, sf: ts.SourceFile): SourceFile {
  const f: SourceFile = {
    path, text, sf, imports: [], named: new Map(), tangineNames: new Map(), tangineSpaces: new Set(),
    topNames: [], funcs: new Map(), consts: new Map(),
  };
  const localExports = new Set<string>();
  const addImport = (lit: ts.Expression) => {
    const spec = stringOf(lit);
    if (spec !== undefined) f.imports.push({ spec, pos: nodePos(path, sf, lit) });
  };
  for (const st of sf.statements) {
    if (ts.isImportDeclaration(st)) {
      addImport(st.moduleSpecifier);
      readImportClause(f, st);
    } else if (ts.isExportDeclaration(st)) {
      if (st.moduleSpecifier) addImport(st.moduleSpecifier);
      else if (st.exportClause && ts.isNamedExports(st.exportClause)) {
        for (const el of st.exportClause.elements) localExports.add((el.propertyName ?? el.name).text);
      }
    } else if (ts.isImportEqualsDeclaration(st) && ts.isExternalModuleReference(st.moduleReference)) {
      addImport(st.moduleReference.expression);
    }
  }
  const visit = (n: ts.Node): void => {
    if (ts.isCallExpression(n) && n.arguments.length >= 1) {
      const callee = n.expression;
      if (callee.kind === ts.SyntaxKind.ImportKeyword || (ts.isIdentifier(callee) && callee.text === "require")) addImport(n.arguments[0]);
    }
    ts.forEachChild(n, visit);
  };
  visit(sf);
  for (const st of sf.statements) readTop(f, st, localExports);
  return f;
}

function readImportClause(f: SourceFile, st: ts.ImportDeclaration): void {
  const spec = stringOf(st.moduleSpecifier);
  const clause = st.importClause;
  if (spec === undefined || !clause?.namedBindings) return;
  const nb = clause.namedBindings;
  if (ts.isNamespaceImport(nb)) {
    if (spec === tangineModule) f.tangineSpaces.add(nb.name.text);
    return;
  }
  for (const el of nb.elements) {
    const orig = (el.propertyName ?? el.name).text;
    f.named.set(el.name.text, { spec, orig });
    if (spec === tangineModule) f.tangineNames.set(el.name.text, orig);
  }
}

function readTop(f: SourceFile, st: ts.Statement, localExports: Set<string>): void {
  if (isDeclare(st)) return;
  const exported = (node: ts.Node, name: string) => hasExport(node) || localExports.has(name);
  const top = (id: ts.Identifier, node: ts.Node) =>
    f.topNames.push({ name: id.text, exported: exported(node, id.text), pos: nodePos(f.path, f.sf, id) });
  if (ts.isFunctionDeclaration(st)) {
    if (!st.name || !st.body) return;
    top(st.name, st);
    if (!f.funcs.has(st.name.text)) {
      const { kind, reason } = hostShape(f, st);
      f.funcs.set(st.name.text, { name: st.name.text, exported: exported(st, st.name.text), kind, reason, pos: nodePos(f.path, f.sf, st.name) });
    }
  } else if ((ts.isClassDeclaration(st) || ts.isEnumDeclaration(st)) && st.name) {
    top(st.name, st);
  } else if (ts.isVariableStatement(st)) {
    const isConst = (st.declarationList.flags & ts.NodeFlags.Const) !== 0;
    for (const d of st.declarationList.declarations) {
      const ids: ts.Identifier[] = [];
      bindingNames(d.name, ids);
      for (const id of ids) top(id, st);
      if (!ts.isIdentifier(d.name)) continue;
      if (isConst && d.initializer && !f.consts.has(d.name.text)) f.consts.set(d.name.text, d.initializer);
      if (d.name.text === "Funcs" && !f.funcsVar) f.funcsVar = d;
    }
  }
}

/** typeKey keys a type annotation: tangine.<Name> for a tangine type under this file's import names, else "?". */
export function typeKey(f: SourceFile, t: ts.TypeNode | undefined): string {
  if (!t || !ts.isTypeReferenceNode(t) || t.typeArguments) return "?";
  const n = t.typeName;
  if (ts.isIdentifier(n)) {
    const orig = f.tangineNames.get(n.text);
    return orig ? "tangine." + orig : "?";
  }
  return ts.isIdentifier(n.left) && f.tangineSpaces.has(n.left.text) ? "tangine." + n.right.text : "?";
}

/** exprKey keys a value expression the same way: tangine.<Name> or tangine.<Name>.<Member>, else "?". */
export function exprKey(f: SourceFile, e: ts.Expression): string {
  if (ts.isIdentifier(e)) {
    const orig = f.tangineNames.get(e.text);
    return orig ? "tangine." + orig : "?";
  }
  if (ts.isPropertyAccessExpression(e)) {
    if (ts.isIdentifier(e.expression) && f.tangineSpaces.has(e.expression.text)) return "tangine." + e.name.text;
    const left = exprKey(f, e.expression);
    return left === "?" ? "?" : left + "." + e.name.text;
  }
  return "?";
}

function isKeyword(t: ts.TypeNode, k: ts.SyntaxKind): boolean {
  return t.kind === k;
}

/** returnKind classifies a declared return type as tangine's signatureKind does, plus the value form. */
function returnKind(t: ts.TypeNode | undefined): Kind | "value" | undefined {
  if (!t) return undefined;
  if (isKeyword(t, ts.SyntaxKind.VoidKeyword)) return "do";
  if (ts.isTupleTypeNode(t) && t.elements.length === 2) {
    const [a, b] = t.elements;
    const verdict =
      isKeyword(a, ts.SyntaxKind.NumberKeyword) || isKeyword(a, ts.SyntaxKind.BooleanKeyword) ||
      (ts.isUnionTypeNode(a) && a.types.length === 2 &&
        a.types.some((x) => isKeyword(x, ts.SyntaxKind.NumberKeyword)) && a.types.some((x) => isKeyword(x, ts.SyntaxKind.BooleanKeyword)));
    return verdict && isKeyword(b, ts.SyntaxKind.UnknownKeyword) ? "rule" : undefined;
  }
  const anyValue = (x: ts.TypeNode) => isKeyword(x, ts.SyntaxKind.UnknownKeyword) || isKeyword(x, ts.SyntaxKind.AnyKeyword);
  if (anyValue(t)) return "value";
  if (ts.isTypeReferenceNode(t) && ts.isIdentifier(t.typeName) && t.typeName.text === "Promise" && t.typeArguments?.length === 1) {
    const arg = t.typeArguments[0];
    if (isKeyword(arg, ts.SyntaxKind.VoidKeyword)) return "do";
    if (anyValue(arg)) return "value";
  }
  return undefined;
}

const neither =
  "is neither a rule (ctx: Context, specs: Specs): [number, unknown] nor a do (ctx: Context, specs: Specs): void | Promise<void>";

/**
 * hostShape gives the kind of the function d of f from its declared
 * signature alone, as tangine's registryCheck reads it: two plain
 * parameters typed tangine Context and Specs, and a rule
 * ([number, unknown], or the older [boolean, unknown] and
 * [number | boolean, unknown]) or do (void, Promise<void>) return type. A
 * generic function and a function returning a value (unknown, any or a
 * Promise of one) have no kind.
 */
export function hostShape(f: SourceFile, d: ts.FunctionDeclaration): { kind?: Kind; reason: string } {
  if (d.typeParameters) return { reason: "has type parameters; a rule or do function is not generic" };
  const ps = d.parameters;
  const plain = (p: ts.ParameterDeclaration) => !p.dotDotDotToken && !p.questionToken && !p.initializer && ts.isIdentifier(p.name);
  const params =
    ps.length === 2 && plain(ps[0]) && plain(ps[1]) && typeKey(f, ps[0].type) === "tangine.Context" && typeKey(f, ps[1].type) === "tangine.Specs";
  const ret = returnKind(d.type);
  if (!params || ret === undefined) return { reason: neither };
  if (ret === "value") {
    return {
      reason:
        "has the value signature (ctx: Context, specs: Specs): unknown; write a do function that gives its results through out: in its usage",
    };
  }
  return { kind: ret, reason: "" };
}

/** constString reads e as a string: a string or no-substitution template literal, or the name of a top-level const of f bound to one. */
export function constString(f: SourceFile, e: ts.Expression): string | undefined {
  const s = stringOf(e);
  if (s !== undefined) return s;
  return ts.isIdentifier(e) ? stringOf(f.consts.get(e.text)) : undefined;
}

/** constKind reads e as FuncKind.Rule or FuncKind.Do of tangine, directly or through a top-level const of f. */
export function constKind(f: SourceFile, e: ts.Expression): Kind | undefined {
  if (ts.isIdentifier(e)) {
    const bound = f.consts.get(e.text);
    return bound && !ts.isIdentifier(bound) ? constKind(f, bound) : undefined;
  }
  switch (exprKey(f, e)) {
    case "tangine.FuncKind.Rule":
      return "rule";
    case "tangine.FuncKind.Do":
      return "do";
    default:
      return undefined;
  }
}
