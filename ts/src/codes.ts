// The diagnostic codes this checker reports. Their meaning, names and texts
// live in ../go/pkg/custom/codes.yaml, the single source for every language;
// tests/codes.test.ts checks that each code here is there under the same
// name and not retired. Codes that have no TypeScript counterpart (TSP-003,
// TSP-004, TSP-005, TSP-006, TSV-001, TSV-002, TSV-003) are not listed.
export const CodeRead = "TSP-001";
export const CodeSyntax = "TSP-002";
export const CodeDuplicate = "TSV-006";
export const CodeFuncsLiteral = "TSV-007";
export const CodeFuncsEntry = "TSV-008";
export const CodeFuncsUsage = "TSV-009";
export const CodeUnregistered = "TSV-010";
export const CodeIO = "TSV-011";
export const CodeDBImport = "TSV-012";
export const CodeDBContract = "TSV-013";

/** codes maps each Go code name to its code, for the codes.yaml test. */
export const codes: Record<string, string> = {
  CodeRead, CodeSyntax, CodeDuplicate, CodeFuncsLiteral, CodeFuncsEntry,
  CodeFuncsUsage, CodeUnregistered, CodeIO, CodeDBImport, CodeDBContract,
};

/** Level is the severity of a diagnostic: check fails the run, lint is advice. */
export type Level = "check" | "lint";

/** codeLevel gives the level the kind letter of code demands: P and V are check, L is lint. */
export function codeLevel(code: string): Level {
  return /^TSL-/.test(code) ? "lint" : "check";
}
