import { describe, expect, it } from "vitest";
import { formatDiagnostic, newDiagnostic, offsetPos, sortDiagnostics } from "../src/diagnostic.js";

describe("diagnostic", () => {
  it("formats file:line:col: CODE [level]: message", () => {
    const d = newDiagnostic({ file: "a.ts", line: 3, col: 7 }, "TSV-010", "m");
    expect(formatDiagnostic(d)).toBe("a.ts:3:7: TSV-010 [check]: m");
  });

  it("sorts by file, line, column, code and message", () => {
    const at = (file: string, line: number, col: number, code: string, msg: string) =>
      newDiagnostic({ file, line, col }, code, msg);
    const got = sortDiagnostics([
      at("b.ts", 1, 1, "TSV-006", "x"),
      at("a.ts", 10, 1, "TSV-006", "x"),
      at("a.ts", 2, 5, "TSV-011", "x"),
      at("a.ts", 2, 5, "TSV-006", "y"),
      at("a.ts", 2, 5, "TSV-006", "x"),
      at("a.ts", 2, 1, "TSV-011", "x"),
    ]).map(formatDiagnostic);
    expect(got).toEqual([
      "a.ts:2:1: TSV-011 [check]: x",
      "a.ts:2:5: TSV-006 [check]: x",
      "a.ts:2:5: TSV-006 [check]: y",
      "a.ts:2:5: TSV-011 [check]: x",
      "a.ts:10:1: TSV-006 [check]: x",
      "b.ts:1:1: TSV-006 [check]: x",
    ]);
  });

  it("gives 1-based lines and byte columns", () => {
    const text = "ab\n가나x";
    expect(offsetPos("f", text, 0)).toEqual({ file: "f", line: 1, col: 1 });
    expect(offsetPos("f", text, text.indexOf("x"))).toEqual({ file: "f", line: 2, col: 7 });
  });
});
