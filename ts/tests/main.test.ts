import { describe, expect, it } from "vitest";
import { run } from "../src/main.js";

/** call runs tangdown on args and gives the exit status with stdout and stderr. */
function call(...args: string[]): { code: number; out: string; err: string } {
  let out = "";
  let err = "";
  const code = run(
    args,
    { write: (s: string) => (out += s) },
    { write: (s: string) => (err += s) },
  );
  return { code, out, err };
}

const C = "tests/testdata/custom";

describe("output", () => {
  it("prints one line per diagnostic in file:line:col: CODE [level]: message, then the count", () => {
    const r = call("check", "custom", `${C}/unregistered`);
    const lines = r.out.trimEnd().split("\n");
    expect(lines).toHaveLength(4);
    for (const l of lines.slice(0, 3)) {
      expect(l).toMatch(/^[^:]+:\d+:\d+: TS[PVL]-\d{3} \[(check|lint)\]: .+$/);
    }
    expect(lines[3]).toBe("check 3, lint 0");
    expect(r.err).toBe(`${C}/unregistered: 3 check diagnostics\n`);
    expect(r.code).toBe(1);
  });

  it("sorts lines by file, then line, then column", () => {
    const r = call("check", "custom", "tests/testdata/std");
    const pos = r.out
      .trimEnd()
      .split("\n")
      .slice(0, -1)
      .map((l) => {
        const m = /^(.+?):(\d+):(\d+): /.exec(l)!;
        return [m[1], Number(m[2]), Number(m[3])] as const;
      });
    for (let i = 1; i < pos.length; i++) {
      const [a, b] = [pos[i - 1], pos[i]];
      const order = a[0] !== b[0] ? (a[0] < b[0] ? -1 : 1) : a[1] - b[1] || a[2] - b[2];
      expect(order).toBeLessThan(0);
    }
    expect(pos).toHaveLength(8);
  });

  it("counts columns in bytes", () => {
    const r = call("check", "custom", `${C}/io`);
    // "/* 한글 */ " is 13 bytes but 9 characters: the specifier starts at byte 43
    expect(r.out.split("\n")[0]).toMatch(/^tests\/testdata\/custom\/io\/index\.ts:1:43: TSV-011 /);
  });
});

describe("exit status", () => {
  it("is 0 with no diagnostic", () => {
    const r = call("check", "custom", `${C}/good`);
    expect(r).toEqual({ code: 0, out: "check 0, lint 0\n", err: "" });
  });

  it("is 1 with a check diagnostic", () => {
    expect(call("check", "custom", `${C}/syntax`).code).toBe(1);
  });

  it("is 1 for a path that does not exist", () => {
    const r = call("check", "custom", "tests/testdata/none");
    expect(r.code).toBe(1);
    expect(r.out).toBe("");
    expect(r.err).toMatch(/ENOENT/);
  });

  it("is 1 for a path that is not a folder", () => {
    const r = call("check", "custom", `${C}/package.json`);
    expect(r).toEqual({ code: 1, out: "", err: `${C}/package.json: not a folder\n` });
  });

  it("is 2 for more than one PATH", () => {
    const r = call("check", "custom", "a", "b");
    expect(r.code).toBe(2);
    expect(r.out).toBe("");
    expect(r.err).toMatch(/^Error: accepts at most 1 arg\(s\), received 2\nUsage:\n  tangdown check custom \[PATH\]\n$/);
  });

  it("is 2 for an unknown command", () => {
    const r = call("lint");
    expect(r.code).toBe(2);
    expect(r.err).toMatch(/^Error: unknown command "lint" for "tangdown"\n/);
    const s = call("check", "go");
    expect(s.code).toBe(2);
    expect(s.err).toMatch(/^Error: unknown command "go" for "tangdown check"\n/);
  });

  it("is 2 for an unknown flag", () => {
    const r = call("check", "custom", "--std", C);
    expect(r.code).toBe(2);
    expect(r.err).toMatch(/^Error: unknown flag: --std\n/);
  });

  it("is 0 for help and for a command without its subcommand", () => {
    expect(call().code).toBe(0);
    expect(call().out).toMatch(/^Usage:\n  tangdown \[command\]/);
    expect(call("check").out).toMatch(/^Usage:\n  tangdown check \[command\]/);
    const h = call("check", "custom", "--help");
    expect(h.code).toBe(0);
    expect(h.out).toMatch(/tangdown check custom \[PATH\]\n$/);
  });
});
