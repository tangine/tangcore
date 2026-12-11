import { existsSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { formatDiagnostic } from "../src/diagnostic.js";
import { parseDir } from "../src/parse-dir.js";

// Each fixture folder under tests/testdata is checked as the CLI would check
// it (the path relative to the package root, where vitest runs), and its
// diagnostics are compared line by line: code, position and message.
const C = "tests/testdata/custom";
const S = "tests/testdata/std";

function lines(path: string): string[] {
  return parseDir(path).map(formatDiagnostic);
}

/** short keeps file:line:col: CODE of each line, for the long I/O and DB texts. */
function short(path: string): string[] {
  return lines(path).map((l) => l.replace(/ \[check\]: .*$/, ""));
}

const ioRoute =
  "a custom function only computes on the values it receives: read and write the database through a model, call an external API through a yongl import client, and use files, sessions, caches and the like through tangostd functions, all called from TANGO";
const dbRoute =
  "tangostd does not access a database: the database belongs to yongol models called by TANGO documents";

describe("good examples give no diagnostic", () => {
  it("custom good (aliases, imports from a sibling file, string keys, multi-line usage)", () => {
    expect(lines(`${C}/good`)).toEqual([]);
  });

  it("std clean packages (pg-format, node:path, fs in std, a clean interface.yaml)", () => {
    expect(lines(`${S}/db/clean`)).toEqual([]);
    expect(lines(`${S}/contract/clean`)).toEqual([]);
  });
});

describe("TSP-001 read", () => {
  it("reports a missing path", () => {
    const got = lines("tests/testdata/none");
    expect(got).toHaveLength(1);
    expect(got[0]).toMatch(/^tests\/testdata\/none:0:0: TSP-001 \[check\]: ENOENT/);
  });

  it("reports a file that cannot be read (a dangling link) and goes on", () => {
    const got = lines(`${C}/read`);
    expect(got).toHaveLength(1);
    expect(got[0]).toMatch(/^tests\/testdata\/custom\/read\/gone\.ts:0:0: TSP-001 \[check\]: ENOENT/);
  });
});

describe("TSP-002 syntax", () => {
  it("reports the error and leaves the file out", () => {
    expect(lines(`${C}/syntax`)).toEqual([
      `${C}/syntax/index.ts:5:25: TSP-002 [check]: ')' expected.`,
    ]);
  });
});

describe("TSV-006 duplicate", () => {
  it("reports a name declared twice in a file and an export declared in two files", () => {
    expect(lines(`${C}/duplicate`)).toEqual([
      `${C}/duplicate/a.ts:3:17: TSV-010 [check]: exported do function Dup is not in Funcs of app/duplicate; TANGO calls only the functions registered there`,
      `${C}/duplicate/a.ts:13:5: TSV-006 [check]: twice is declared again in app/duplicate; first declared at ${C}/duplicate/a.ts:12:7`,
      `${C}/duplicate/b.ts:4:17: TSV-006 [check]: Dup is declared again in app/duplicate; first declared at ${C}/duplicate/a.ts:3:17`,
    ]);
  });
});

describe("TSV-007 Funcs literal", () => {
  const whole = (p: string) =>
    `Funcs in app/${p} is not initialized with a Registry object literal (export const Funcs: Registry = {...}), so its entries cannot be read`;

  it("reports a Funcs that is not an object literal, and then no TSV-010", () => {
    expect(lines(`${C}/funcs-call`)).toEqual([
      `${C}/funcs-call/index.ts:8:14: TSV-007 [check]: ${whole("funcs-call")}`,
    ]);
  });

  it("reports a Funcs without the Registry type", () => {
    expect(lines(`${C}/funcs-untyped`)).toEqual([
      `${C}/funcs-untyped/index.ts:4:14: TSV-007 [check]: ${whole("funcs-untyped")}`,
    ]);
  });

  it("reports each entry that cannot be read", () => {
    const f = `${C}/funcs-literal/index.ts`;
    const shape = "{ fn: Name, kind: FuncKind.Rule | FuncKind.Do, usage: ... }";
    expect(lines(`${C}/funcs-literal`)).toEqual([
      `${f}:8:3: TSV-007 [check]: Funcs entry in app/funcs-literal is not keyed by a name or a string literal (Name: { fn: Name, kind: FuncKind.Rule, usage: ... })`,
      `${f}:9:3: TSV-007 [check]: Funcs entry NotLiteral is not a FuncEntry literal ${shape}`,
      `${f}:10:3: TSV-007 [check]: Funcs entry NotKeyed is not a keyed FuncEntry literal ${shape}`,
      `${f}:11:3: TSV-007 [check]: Funcs entry Unknown has the unknown field note; a FuncEntry has fn, kind and usage`,
      `${f}:12:3: TSV-007 [check]: Funcs entry NoKind has no kind`,
      `${f}:13:3: TSV-007 [check]: Funcs entry BadKind has a kind that is not FuncKind.Rule or FuncKind.Do`,
      `${f}:14:3: TSV-007 [check]: Funcs entry InvalidKind has a kind that is not FuncKind.Rule or FuncKind.Do`,
      `${f}:15:3: TSV-007 [check]: Funcs entry UsageCall has a usage that is not a string literal`,
      `${f}:16:3: TSV-007 [check]: Funcs entry UsageConst has a usage that is not a string literal`,
    ]);
  });
});

describe("TSV-008 Funcs entry", () => {
  it("reports every fn that is not the exported rule or do function of its key", () => {
    const f = `${C}/funcs-entry/index.ts`;
    expect(lines(`${C}/funcs-entry`)).toEqual([
      `${f}:6:3: TSV-008 [check]: Funcs entry NoFn has no fn`,
      `${f}:7:3: TSV-008 [check]: Funcs entry Arrow has an fn that is not the name of a function of this package`,
      `${f}:8:3: TSV-008 [check]: Funcs entry Key has fn IsRight; the key must be the function name`,
      `${f}:9:3: TSV-008 [check]: Funcs entry Missing has fn Missing, which is not a function declared in this package`,
      `${f}:10:3: TSV-008 [check]: Funcs entry slugify has fn slugify, which is not a function declared in this package`,
      `${f}:11:3: TSV-008 [check]: Funcs entry Hidden has fn Hidden, which is not exported`,
      `${f}:12:3: TSV-008 [check]: Funcs entry Generic has fn Generic, which has type parameters; a rule or do function is not generic`,
      `${f}:13:3: TSV-008 [check]: Funcs entry Value has fn Value, which has the value signature (ctx: Context, specs: Specs): unknown; write a do function that gives its results through out: in its usage`,
      `${f}:14:3: TSV-008 [check]: Funcs entry Neither has fn Neither, which is neither a rule (ctx: Context, specs: Specs): [number, unknown] nor a do (ctx: Context, specs: Specs): void | Promise<void>`,
      `${f}:15:3: TSV-008 [check]: Funcs entry Renamed has fn Renamed, which is the function Other; the key must be the function name`,
      `${f}:16:3: TSV-008 [check]: Funcs entry Sibling has kind FuncKind.Rule, but its fn Sibling is a do function`,
      `${f}:17:3: TSV-008 [check]: Funcs entry IsRight has kind FuncKind.Do, but its fn IsRight is a rule function`,
      `${C}/funcs-entry/other.ts:3:17: TSV-010 [check]: exported rule function Other is not in Funcs of app/funcs-entry; TANGO calls only the functions registered there`,
    ]);
  });
});

describe("TSV-009 Funcs usage", () => {
  it("reports a usage toulmin parseUsage rejects and a rule with out:", () => {
    const f = `${C}/funcs-usage/index.ts`;
    expect(lines(`${C}/funcs-usage`)).toEqual([
      `${f}:4:3: TSV-009 [check]: Funcs entry BadName has an invalid usage: usage: in.Bad_Name: name must be lowercase kebab-case`,
      `${f}:5:3: TSV-009 [check]: Funcs entry RuleOut has an invalid usage: a rule has no out:`,
      `${f}:6:3: TSV-009 [check]: Funcs entry TwoWild has an invalid usage: usage: in: "*" (any input name) must be the only name`,
      `${f}:7:3: TSV-009 [check]: Funcs entry BadTop has an invalid usage: usage: unknown key "args" (want in or out)`,
    ]);
  });
});

describe("TSV-010 unregistered", () => {
  it("reports each exported rule or do function left out of Funcs", () => {
    const m = (kind: string, name: string) =>
      `exported ${kind} function ${name} is not in Funcs of app/unregistered; TANGO calls only the functions registered there`;
    expect(lines(`${C}/unregistered`)).toEqual([
      `${C}/unregistered/dos.ts:3:23: TSV-010 [check]: ${m("do", "Send")}`,
      `${C}/unregistered/index.ts:11:17: TSV-010 [check]: ${m("rule", "IsOut")}`,
      `${C}/unregistered/index.ts:15:10: TSV-010 [check]: ${m("do", "hidden")}`,
    ]);
  });

  it("reports them when the package has no Funcs", () => {
    expect(lines(`${C}/no-funcs`)).toEqual([
      `${C}/no-funcs/index.ts:4:17: TSV-010 [check]: exported do function Run is not in Funcs of app/no-funcs; TANGO calls only the functions registered there`,
    ]);
  });
});

describe("TSV-011 I/O import (custom)", () => {
  const f = `${C}/io/index.ts`;

  it("reports every import form of an I/O library, at the specifier, in bytes", () => {
    expect(short(`${C}/io`)).toEqual([
      `${f}:1:43: TSV-011`,
      `${f}:2:27: TSV-011`,
      `${f}:4:19: TSV-011`,
      `${f}:5:21: TSV-011`,
      `${f}:7:25: TSV-011`,
      `${f}:8:22: TSV-011`,
      `${f}:11:27: TSV-011`,
      `${f}:12:22: TSV-011`,
    ]);
  });

  it("names the import and the route", () => {
    expect(lines(`${C}/io`)[0]).toBe(
      `${f}:1:43: TSV-011 [check]: app/io imports "node:fs", which does database, network, process or file I/O; ${ioRoute}`,
    );
  });

  it("does not hold for tangostd", () => {
    expect(lines(`${S}/db/user`).some((l) => l.includes("TSV-011"))).toBe(false);
  });
});

describe("TSV-012 DB import (std)", () => {
  it("reports direct imports and imports that reach one through a package", () => {
    const m = (p: string, spec: string, chain: string) =>
      `${p} imports "${spec}", which accesses a database (${chain}); ${dbRoute}`;
    expect(lines(`${S}/db`)).toEqual([
      `${S}/db/store/index.ts:1:22: TSV-012 [check]: ${m("tangostd/db/store", "pg", "tangostd/db/store → pg")}`,
      `${S}/db/store/index.ts:2:29: TSV-012 [check]: ${m("tangostd/db/store", "mysql2/promise", "tangostd/db/store → mysql2/promise")}`,
      `${S}/db/user/index.ts:2:28: TSV-012 [check]: ${m("tangostd/db/user", "../store/index.js", "tangostd/db/user → tangostd/db/store → pg")}`,
    ]);
  });

  it("does not hold for custom code (TSV-011 covers it)", () => {
    expect(lines(`${C}/io`).some((l) => l.includes("TSV-012"))).toBe(false);
  });
});

describe("TSV-013 DB contract (std)", () => {
  it("reports each of the five signs at its first match", () => {
    const f = `${S}/contract/sql/interface.yaml`;
    const m = (what: string) =>
      `interface.yaml declares ${what}, making an injected store a database; ${dbRoute}`;
    expect(lines(`${S}/contract`)).toEqual([
      `${f}:5:38: TSV-013 [check]: ${m("a postgres implementation contract")}`,
      `${f}:6:1: TSV-013 [check]: ${m("a SQL port (ports[].query)")}`,
      `${f}:8:1: TSV-013 [check]: ${m("canonical_ddl or canonical_queries")}`,
      `${f}:9:3: TSV-013 [check]: ${m("a DDL statement")}`,
      `${f}:11:3: TSV-013 [check]: ${m("a SQL query statement")}`,
    ]);
  });
});

const tangostd = join(homedir(), "6-github/toulminhq/tangostd/ts");

describe.skipIf(!existsSync(join(tangostd, "package.json")))("tangostd/ts", () => {
  it("has no diagnostic", () => {
    expect(lines(tangostd)).toEqual([]);
  });
});

describe("std and custom", () => {
  it("reads the target from the nearest package.json", () => {
    // custom/good/interface.yaml declares canonical_ddl, which only tangostd may not
    expect(lines(`${C}`).some((l) => l.includes("TSV-013") || l.includes("TSV-012"))).toBe(false);
    expect(lines(`${S}`).some((l) => l.includes("TSV-011"))).toBe(false);
  });

  it("checks the whole tree sorted by file, line and column", () => {
    const got = parseDir(S);
    const keys = got.map((d) => [d.file, d.line, d.col]);
    const sorted = [...keys].sort((a, b) =>
      a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : (a[1] as number) - (b[1] as number) || (a[2] as number) - (b[2] as number),
    );
    expect(keys).toEqual(sorted);
    expect(got).toHaveLength(8);
  });
});
