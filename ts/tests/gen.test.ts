import { expect, it } from "vitest";
import { existsSync, readdirSync, mkdtempSync, symlinkSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { tmpdir } from "node:os";
import { execFileSync } from "node:child_process";
import { run } from "../src/main.js";
import { generate } from "../src/gen.js";

const english = [
  "## tango:Subject",
  "- this document is `Portable` of `sample`",
  "## tango:Rules",
  "- `positive` uses `positive` with {value: ctx[\"x\"]}",
  "## tango:Cases",
  "- in case of `good`",
  "  1. `positive` is a general rule",
  "- in case of `gate`",
  "  1. `passed` is a general rule checking `good` for all `x` in ctx[\"xs\"]",
  "  2. `blocked` is an except rule checking `good` for any `x` in ctx[\"blocked\"]",
  "  3. don't `passed` when `blocked`",
  "## tango:Provides",
  "- provides `inspect`",
  "  1. `xs` is required",
  "  2. for each `x` in ctx[\"xs\"]",
  "    1. do `measure` into {rows: ctx[\"rows\"]}",
  "    2. for each `y` in ctx[\"rows\"]",
  "      1. do `record` once with {value: ctx[\"y\"], full: judgments[\"good\"], score: judgments[\"good\"][\"verdict\"], details: ctx[\"judgments\"][\"good\"][\"results\"]} when `good`",
  "## tango:Internal",
  "- on start",
  "  1. do `start` once",
  "- every 1ms until `good`",
  "  1. do `step`",
  "- every 1hour",
  "  1. do `step`",
].join("\n");

const korean = [
  "## tango:주제",
  "- 이 문서는 `sample` 의 `Portable` 이다",
  "## tango:규칙",
  "- `positive` 는 {value: 맥락[\"x\"]} 을 기준으로 하는 `positive` 쓰는 규칙이다",
  "## tango:사안",
  "- `good` 의 경우에",
  "  1. `positive` 는 일반 규칙이다",
  "- `gate` 의 경우에",
  "  1. `passed` 는 맥락[\"xs\"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다",
  "  2. `blocked` 는 맥락[\"blocked\"] 의 `x` 중 하나라도 `good` 판정 쓰는 예외 규칙이다",
  "  3. `blocked` 면 `passed` 무효다",
  "## tango:업무",
  "- `inspect` 를 한다면",
  "  1. `xs` 는 필수다",
  "  2. 맥락[\"xs\"] 의 각 `x` 에 대하여",
  "    1. `measure` 해서 {rows: 맥락[\"rows\"]} 에 쓴다",
  "    2. 맥락[\"rows\"] 의 모든 `y` 에 대하여",
  "      1. `good` 면 한 번만 {value: 맥락[\"y\"], full: 판정[\"good\"], score: 판정[\"good\"][\"verdict\"], details: 맥락[\"judgments\"][\"good\"][\"results\"]} 로 `record` 한다",
  "## tango:내부",
  "- start 발생 시",
  "  1. 한 번만 `start` 한다",
  "- 매 1ms마다, `good` 까지",
  "  1. `step` 한다",
  "- 매 1시간마다",
  "  1. `step` 한다",
].join("\n");

it("compiles and runs equivalent Korean and English cases and nested endpoint scopes", () => {
  expect(generate(korean)).toBe(generate(english));
  const cwd = mkdtempSync(join(tmpdir(), "tango-ts-"));
  symlinkSync(resolve("node_modules"), join(cwd, "node_modules"), "dir");
  writeFileSync(join(cwd, "package.json"), '{"type":"module"}');
  const source = join(cwd, "demo.tango.md");
  writeFileSync(source, korean);
  expect(run(["gen", source, "-t", "ts", "-o", cwd], process.stdout, process.stderr)).toBe(0);
  execFileSync(process.execPath, [resolve("node_modules/typescript/bin/tsc"), "--strict", "--skipLibCheck",
    "--module", "NodeNext", "--target", "es2022", "demo.ts"], { cwd, timeout: 12000 });
  execFileSync(process.execPath, ["--input-type=module", "-e", `
    import assert from "node:assert/strict";
    import {cases, provides, internal} from "./demo.js";
    import {newContext, FuncKind, arg, specsSet} from "toulmin";
    const ctx = newContext(), seen = [];
    let starts = 0, ticks = 0;
    const local = {
      start: {kind: FuncKind.Do, fn: () => { starts++; }},
      step: {kind: FuncKind.Do, fn: c => {
        if (++ticks === 1) throw new Error("retry next tick");
        c.set("x", 1);
      }},
      positive: {kind: FuncKind.Rule, fn: (c,s) => [arg(c,s,"value") > 0 ? 1 : -1, null]},
      measure: {kind: FuncKind.Do, fn: (c,s) => specsSet(s,c,"rows",[c.get("x"), c.get("x")*10])},
      record: {kind: FuncKind.Do, fn: async (c,s) => {
        c.set("judgments", { forged: true });
        const full = arg(c,s,"full");
        assert.equal(arg(c,s,"score"),1);
        assert.equal(full.verdict,1);
        assert.equal(full.results,arg(c,s,"details"));
        assert.equal(full.results.length,1);
        seen.push(arg(c,s,"value"));
      }},
    };
    await assert.rejects(provides.inspect(ctx, local), /required/);
    ctx.set("xs", [1,2]); ctx.set("blocked", []);
    assert.equal(cases.gate(ctx,local)[0].verdict,1);
    ctx.set("blocked", [0,4]);
    assert.equal(cases.gate(ctx,local)[0].verdict,-1);
    ctx.set("xs", [1,-1,2]);
    await provides.inspect(ctx,local);
    await provides.inspect(ctx,local);
    assert.deepEqual(seen,[1,10,2,20]);
    assert.equal(ctx.get("rows"),undefined);
    assert.equal(ctx.get("judgments").good, undefined);
    assert.equal(ctx.get("judgments").gate.verdict,-1);
    ctx.set("xs", "invalid");
    await assert.rejects(provides.inspect(ctx,local), /expected array/);
    assert.equal(internal[0].event, "start");
    await internal[0].run(ctx,local);
    await internal[0].run(ctx,local);
    assert.equal(starts,1);
    ctx.set("x",0);
    await internal[1].run(ctx,local);
    assert.equal(ticks,2);
    assert.equal(internal[2].interval,3600000);
    const cancel = new AbortController();
    const running = internal[2].run(ctx,local,cancel.signal);
    cancel.abort();
    await running;
    assert.equal(ticks,2);
  `], { cwd, timeout: 5000 });
}, 20000);

it("rejects malformed bodies, bindings, references and case cycles", () => {
  for (const source of [
    english.replace("every 1hour", "every 7:00"),
    english.replace("every 1hour", "every 0s"),
    english.replace('rows: ctx["rows"]', 'rows: judgments["good"]'),
    english.replace('rows: ctx["rows"]', 'rows: ctx["judgments"]["good"]'),
    korean.replace('rows: 맥락["rows"]', 'rows: 판정["good"]["verdict"]'),
    english.replace('["verdict"]', '["unknown"]'),
    english.replace('for each `x`', 'for each `judgments`'),
    english.replace("## tango:Provides", "  4. don't `blocked` when `passed`\n## tango:Provides"),
    english.replace("until `good`", "until `unknown`"),
    english.replace("do `start` once", 'for each `x` in ctx["xs"]'),
    english.replace("1. `positive`", "2. `positive`"),
    english.replace("value: ctx", "value: 1, value: ctx"),
    english.replace("when `good`", "when `missing`"),
    english.replace("checking `good`", "checking `gate`"),
    english.replace("`passed` is", "`positive` is"),
    english.replace("general rule checking", "general rule, level fail checking"),
    english.replace("`positive` is a general rule", "`positive` is a general rule, level fail"),
    english.replace("general rule checking", "general rule for none checking"),
    english.replace('rows: ctx["rows"]', 'rows: 2'),
  ]) expect(() => generate(source)).toThrow();
});

it("generates a folder without partially writing invalid documents", () => {
  const dir = mkdtempSync(join(tmpdir(), "tango-ts-folder-"));
  const dest = join(dir, "out");
  writeFileSync(join(dir, "a.tango.md"), english);
  writeFileSync(join(dir, "b.tango.md"), korean + "\n  3. invalid");
  const diagnostics: string[] = [];
  const command = () => run(["gen", dir, "-o", dest], process.stdout, { write: s => diagnostics.push(s) });
  expect(command()).toBe(1);
  expect(diagnostics.join("")).toContain("b.tango.md");
  expect(existsSync(dest)).toBe(false);
  writeFileSync(join(dir, "b.tango.md"), korean);
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("duplicate declaration");
  expect(existsSync(dest)).toBe(false);
  writeFileSync(join(dir, "b.tango.md"), [
    "## tango:주제",
    "- 이 문서는 `sample` 의 `두번째` 이다",
    "## tango:업무",
    "- `저장` 을 한다면",
    "  1. `good` 면 `save` 한다",
  ].join("\n"));
  expect(command()).toBe(0);
  expect(readdirSync(dest).sort()).toEqual(["a.ts", "b.ts"]);
});

it("expands every pair of a supersession chain", () => {
  const source = english.replace("## tango:Provides",
    "  4. `other` is a general rule checking `good`\n  5. supersede in order: `passed` > `blocked` > `other`\n## tango:Provides");
  expect(generate(source).match(/\.supersedes\(/g)).toHaveLength(3);
});

it("resolves sibling cases, conditions, until and rules with the declaring document's aliases", () => {
  const dir = mkdtempSync(join(tmpdir(), "tango-ts-siblings-"));
  const dest = join(dir, "out");
  symlinkSync(resolve("node_modules"), join(dir, "node_modules"), "dir");
  writeFileSync(join(dir, "package.json"), '{"type":"module"}');
  const first = [
    "## tango:Subject",
    "- this document is `Source` of `sample`",
    "## tango:See",
    "- see `host` from `./judge.js`",
    "## tango:Rules",
    '- `positive` uses `host`.`positive` with {value: ctx["x"]}',
    "## tango:Cases",
    "- in case of `good`",
    "  1. `info only` is required",
    "  2. `positive` is a general rule",
  ].join("\n");
  const second = [
    "## tango:주제",
    "- 이 문서는 `sample` 의 `검사` 이다",
    "## tango:참조",
    "- `host` 는 `./action.js` 에서 참조한다",
    "## tango:사안",
    "- `판정` 의 경우에",
    '  1. `모두` 는 맥락["xs"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다',
    "- `직접` 의 경우에",
    "  1. `positive` 는 일반 규칙이다",
    "## tango:업무",
    "- `저장` 을 한다면",
    "  1. `good` 면 `host`.`save` 한다",
    "## tango:내부",
    "- 매 1ms마다, `good` 까지",
    "  1. `host`.`save` 한다",
  ].join("\n");
  writeFileSync(join(dir, "z.tango.md"), first);
  writeFileSync(join(dir, "a.tango.md"), second);
  const diagnostics: string[] = [];
  const command = () => run(["gen", dir, "-o", dest], process.stdout, { write: s => diagnostics.push(s) });
  expect(command()).toBe(0);
  writeFileSync(join(dest, "judge.ts"), `import { arg, FuncKind, type Registry } from "toulmin";
export const Funcs: Registry = {
  positive: {kind:FuncKind.Rule, fn:(ctx,specs) => [arg<number>(ctx,specs,"value") > 0, null] as [boolean, null]},
};`);
  writeFileSync(join(dest, "action.ts"), `import { FuncKind, type Registry } from "toulmin";
export const Funcs: Registry = {
  save: {kind:FuncKind.Do, fn:ctx => { ctx.set("saved", Number(ctx.get("saved") ?? 0) + 1); }},
};`);
  execFileSync(process.execPath, [resolve("node_modules/typescript/bin/tsc"), "--strict", "--skipLibCheck",
    "--module", "NodeNext", "--target", "es2022", "a.ts", "z.ts"], { cwd: dest, timeout: 12000 });
  execFileSync(process.execPath, ["--input-type=module", "-e", `
    import assert from "node:assert/strict";
    import {cases, provides, internal} from "./a.js";
    import {newContext} from "toulmin";
    const ctx = newContext();
    ctx.set("xs", [1,2]); ctx.set("x", 1);
    assert.equal(cases.판정(ctx)[0].verdict, 1);
    assert.equal(cases.직접(ctx)[0].verdict, 1);
    await provides.저장(ctx);
    await internal[0].run(ctx);
    assert.equal(ctx.get("saved"), 1);
    ctx.set("xs", [0,2]); ctx.set("x", -1);
    assert.deepEqual(cases.판정(ctx), []);
    await provides.저장(ctx);
    assert.equal(ctx.get("saved"), 1);
  `], { cwd: dest, timeout: 5000 });
  writeFileSync(join(dir, "z.tango.md"), first.replace("`positive` is a general rule", "`via` is a general rule checking `판정`"));
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("cycle");
  writeFileSync(join(dir, "z.tango.md"), first.replace("of `sample`", "of `other`"));
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("mixed packages");
}, 20000);
