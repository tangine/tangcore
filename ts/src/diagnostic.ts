import { codeLevel, type Level } from "./codes.js";

/**
 * Pos is a location in a checked file or folder. line and col are 1-based
 * and col counts UTF-8 bytes; 0 means unknown (a whole-file or folder
 * problem has line 0).
 */
export interface Pos {
  file: string;
  line: number;
  col: number;
}

/** Diagnostic is one finding: where, which code, its level and the message. */
export interface Diagnostic extends Pos {
  code: string;
  level: Level;
  message: string;
}

/** newDiagnostic builds a diagnostic whose level follows the code. */
export function newDiagnostic(at: Pos, code: string, message: string): Diagnostic {
  return { file: at.file, line: at.line, col: at.col, code, level: codeLevel(code), message };
}

/** formatDiagnostic renders d as "file:line:col: CODE [level]: message". */
export function formatDiagnostic(d: Diagnostic): string {
  return `${d.file}:${d.line}:${d.col}: ${d.code} [${d.level}]: ${d.message}`;
}

function cmp(a: string | number, b: string | number): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

/** sortDiagnostics orders diags by file, line, column, code, then message. */
export function sortDiagnostics(diags: Diagnostic[]): Diagnostic[] {
  return diags.sort(
    (a, b) => cmp(a.file, b.file) || cmp(a.line, b.line) || cmp(a.col, b.col) || cmp(a.code, b.code) || cmp(a.message, b.message),
  );
}

/** offsetPos gives the position of the UTF-16 offset off of text (file p): 1-based line and byte column. */
export function offsetPos(p: string, text: string, off: number): Pos {
  const lineStart = text.lastIndexOf("\n", off - 1) + 1;
  let line = 1;
  for (let i = text.indexOf("\n"); i !== -1 && i < off; i = text.indexOf("\n", i + 1)) line++;
  return { file: p, line, col: Buffer.byteLength(text.slice(lineStart, off), "utf8") + 1 };
}
