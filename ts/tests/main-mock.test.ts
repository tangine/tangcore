import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Diagnostic } from "../src/diagnostic.js";

// parseDir is replaced here to reach the outcomes no fixture gives: a lint
// diagnostic (no TSL code is reported yet) and an internal error.
const parseDir = vi.fn<(path: string) => Diagnostic[]>();
vi.mock("../src/parse-dir.js", () => ({ parseDir: (p: string) => parseDir(p) }));

const { run } = await import("../src/main.js");

function call(...args: string[]): { code: number; out: string; err: string } {
  let out = "";
  let err = "";
  const code = run(args, { write: (s: string) => (out += s) }, { write: (s: string) => (err += s) });
  return { code, out, err };
}

const lint: Diagnostic = { file: "a.ts", line: 1, col: 1, code: "TSL-001", level: "lint", message: "advice" };

describe("exit status (parseDir replaced)", () => {
  // braces: a function returned from beforeEach would be run as its teardown
  beforeEach(() => {
    parseDir.mockReset();
  });

  it("is 0 with lint diagnostics only", () => {
    parseDir.mockReturnValue([lint]);
    expect(call("check", "custom", ".")).toEqual({
      code: 0,
      out: "a.ts:1:1: TSL-001 [lint]: advice\ncheck 0, lint 1\n",
      err: "",
    });
  });

  it("checks . when PATH is omitted", () => {
    parseDir.mockReturnValue([]);
    expect(call("check", "custom").code).toBe(0);
    expect(parseDir).toHaveBeenCalledWith(".");
  });

  it("is 3 for an internal error", () => {
    parseDir.mockImplementation(() => {
      throw new Error("boom");
    });
    const r = call("check", "custom", ".");
    expect(r.code).toBe(3);
    expect(r.err).toMatch(/^tangdown: internal error \(please report this bug\): Error: boom/);
  });
});
