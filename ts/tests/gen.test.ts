import { expect, it } from "vitest";
import { existsSync, readdirSync, mkdtempSync, symlinkSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { tmpdir } from "node:os";
import { execFileSync } from "node:child_process";
import { run } from "../src/main.js";
import { generate } from "../src/gen.js";

const english = [
  "## tangdown:Subject",
  "- this document is `Portable` of `sample`",
  "## tangdown:Rules",
  "- `positive` uses `positive` with {value: ctx[\"x\"]}",
  "## tangdown:Cases",
  "- in case of `good`",
  "  1. `positive` is a general rule",
  "- in case of `gate`",
  "  1. `passed` is a general rule checking `good` for all `x` in ctx[\"xs\"]",
  "  2. `blocked` is an except rule checking `good` for any `x` in ctx[\"blocked\"]",
  "  3. don't `passed` when `blocked`",
  "## tangdown:Provides",
  "- provides `inspect`",
  "  1. `xs` is required",
  "  2. for each `x` in ctx[\"xs\"]",
  "    1. do `measure` into {rows: ctx[\"rows\"]}",
  "    2. for each `y` in ctx[\"rows\"]",
  "      1. do `record` once with {value: ctx[\"y\"], full: judgments[\"good\"], score: judgments[\"good\"][\"verdict\"], details: ctx[\"judgments\"][\"good\"][\"results\"]} when `good`",
  "## tangdown:Internal",
  "- on start",
  "  1. do `start` once",
  "- every 1ms until `good`",
  "  1. do `step`",
  "- every 1hour",
  "  1. do `step`",
].join("\n");

const korean = [
  "## tangdown:주제",
  "- 이 문서는 `sample` 의 `Portable` 이다",
  "## tangdown:규칙",
  "- `positive` 는 {value: 맥락[\"x\"]} 을 기준으로 하는 `positive` 쓰는 규칙이다",
  "## tangdown:사안",
  "- `good` 의 경우에",
  "  1. `positive` 는 일반 규칙이다",
  "- `gate` 의 경우에",
  "  1. `passed` 는 맥락[\"xs\"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다",
  "  2. `blocked` 는 맥락[\"blocked\"] 의 `x` 중 하나라도 `good` 판정 쓰는 예외 규칙이다",
  "  3. `blocked` 면 `passed` 무효다",
  "## tangdown:업무",
  "- `inspect` 를 한다면",
  "  1. `xs` 는 필수다",
  "  2. 맥락[\"xs\"] 의 각 `x` 에 대하여",
  "    1. `measure` 해서 {rows: 맥락[\"rows\"]} 에 쓴다",
  "    2. 맥락[\"rows\"] 의 모든 `y` 에 대하여",
  "      1. `good` 면 한 번만 {value: 맥락[\"y\"], full: 판정[\"good\"], score: 판정[\"good\"][\"verdict\"], details: 맥락[\"judgments\"][\"good\"][\"results\"]} 로 `record` 한다",
  "## tangdown:내부",
  "- start 발생 시",
  "  1. 한 번만 `start` 한다",
  "- 매 1ms마다, `good` 까지",
  "  1. `step` 한다",
  "- 매 1시간마다",
  "  1. `step` 한다",
].join("\n");

it("compiles and runs equivalent Korean and English cases and nested endpoint scopes", () => {
  expect(generate(korean)).toBe(generate(english));
  const cwd = mkdtempSync(join(tmpdir(), "tangdown-ts-"));
  symlinkSync(resolve("node_modules"), join(cwd, "node_modules"), "dir");
  writeFileSync(join(cwd, "package.json"), '{"type":"module"}');
  const source = join(cwd, "demo.tangdown.md");
  writeFileSync(source, korean);
  expect(run(["gen", source, "-t", "ts", "-o", cwd], process.stdout, process.stderr)).toBe(0);
  execFileSync(process.execPath, [resolve("node_modules/typescript/bin/tsc"), "--strict", "--skipLibCheck",
    "--module", "NodeNext", "--target", "es2022", "demo.ts"], { cwd, timeout: 12000 });
  execFileSync(process.execPath, ["--input-type=module", "-e", `
    import assert from "node:assert/strict";
    import {cases, provides, internal} from "./demo.js";
    import {newContext, FuncKind, arg, specsSet} from "tangine";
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
    assert.equal(cases.gate(ctx,local)[0],1);
    ctx.set("blocked", [0,4]);
    assert.equal(cases.gate(ctx,local)[0],-1);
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
    english.replace("## tangdown:Provides", "  4. don't `blocked` when `passed`\n## tangdown:Provides"),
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
  const dir = mkdtempSync(join(tmpdir(), "tangdown-ts-folder-"));
  const dest = join(dir, "out");
  writeFileSync(join(dir, "a.tangdown.md"), english);
  writeFileSync(join(dir, "b.tangdown.md"), korean + "\n  3. invalid");
  const diagnostics: string[] = [];
  const command = () => run(["gen", dir, "-o", dest], process.stdout, { write: s => diagnostics.push(s) });
  expect(command()).toBe(1);
  expect(diagnostics.join("")).toContain("b.tangdown.md");
  expect(existsSync(dest)).toBe(false);
  writeFileSync(join(dir, "b.tangdown.md"), korean);
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("duplicate declaration");
  expect(existsSync(dest)).toBe(false);
  writeFileSync(join(dir, "b.tangdown.md"), [
    "## tangdown:주제",
    "- 이 문서는 `sample` 의 `두번째` 이다",
    "## tangdown:업무",
    "- `저장` 을 한다면",
    "  1. `good` 면 `save` 한다",
  ].join("\n"));
  expect(command()).toBe(0);
  expect(readdirSync(dest).sort()).toEqual(["a.ts", "b.ts"]);
});

it("expands every pair of a supersession chain", () => {
  const source = english.replace("## tangdown:Provides",
    "  4. `other` is a general rule checking `good`\n  5. don't `passed` when `other`\n  6. supersede in order: `passed` > `blocked` > `other`\n## tangdown:Provides");
  expect(generate(source).match(/\.supersedes\(/g)).toHaveLength(3);
});

it("resolves sibling cases, conditions, until and rules with the declaring document's aliases", () => {
  const dir = mkdtempSync(join(tmpdir(), "tangdown-ts-siblings-"));
  const dest = join(dir, "out");
  symlinkSync(resolve("node_modules"), join(dir, "node_modules"), "dir");
  writeFileSync(join(dir, "package.json"), '{"type":"module"}');
  const first = [
    "## tangdown:Subject",
    "- this document is `Source` of `sample`",
    "## tangdown:See",
    "- see `host` from `./judge.js`",
    "## tangdown:Rules",
    '- `positive` uses `host`.`positive` with {value: ctx["x"]}',
    "## tangdown:Cases",
    "- in case of `good`",
    "  1. `info only` is required",
    "  2. `positive` is a general rule",
  ].join("\n");
  const second = [
    "## tangdown:주제",
    "- 이 문서는 `sample` 의 `검사` 이다",
    "## tangdown:참조",
    "- `host` 는 `./action.js` 에서 참조한다",
    "## tangdown:사안",
    "- `판정` 의 경우에",
    '  1. `모두` 는 맥락["xs"] 의 모든 `x` 가 `good` 판정 쓰는 일반 규칙이다',
    "- `직접` 의 경우에",
    "  1. `positive` 는 일반 규칙이다",
    "## tangdown:업무",
    "- `저장` 을 한다면",
    "  1. `good` 면 `host`.`save` 한다",
    "## tangdown:내부",
    "- 매 1ms마다, `good` 까지",
    "  1. `host`.`save` 한다",
  ].join("\n");
  writeFileSync(join(dir, "z.tangdown.md"), first);
  writeFileSync(join(dir, "a.tangdown.md"), second);
  const diagnostics: string[] = [];
  const command = () => run(["gen", dir, "-o", dest], process.stdout, { write: s => diagnostics.push(s) });
  expect(command()).toBe(0);
  writeFileSync(join(dest, "judge.ts"), `import { arg, FuncKind, type Registry } from "tangine";
export const Funcs: Registry = {
  positive: {kind:FuncKind.Rule, fn:(ctx,specs) => [arg<number>(ctx,specs,"value") > 0, null] as [boolean, null]},
};`);
  writeFileSync(join(dest, "action.ts"), `import { FuncKind, type Registry } from "tangine";
export const Funcs: Registry = {
  save: {kind:FuncKind.Do, fn:ctx => { ctx.set("saved", Number(ctx.get("saved") ?? 0) + 1); }},
};`);
  execFileSync(process.execPath, [resolve("node_modules/typescript/bin/tsc"), "--strict", "--skipLibCheck",
    "--module", "NodeNext", "--target", "es2022", "a.ts", "z.ts"], { cwd: dest, timeout: 12000 });
  execFileSync(process.execPath, ["--input-type=module", "-e", `
    import assert from "node:assert/strict";
    import {cases, provides, internal} from "./a.js";
    import {newContext} from "tangine";
    const ctx = newContext();
    ctx.set("xs", [1,2]); ctx.set("x", 1);
    assert.equal(cases.판정(ctx)[0], 1);
    assert.equal(cases.직접(ctx)[0], 1);
    await provides.저장(ctx);
    await internal[0].run(ctx);
    assert.equal(ctx.get("saved"), 1);
    ctx.set("xs", [0,2]); ctx.set("x", -1);
    assert.equal(cases.판정(ctx)[0], -1);
    await provides.저장(ctx);
    assert.equal(ctx.get("saved"), 1);
  `], { cwd: dest, timeout: 5000 });
  writeFileSync(join(dir, "z.tangdown.md"), first.replace("`positive` is a general rule", "`via` is a general rule checking `판정`"));
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("cycle");
  writeFileSync(join(dir, "z.tangdown.md"), first.replace("of `sample`", "of `other`"));
  expect(command()).toBe(1);
  expect(diagnostics.at(-1)).toContain("mixed packages");
}, 20000);

it("executes case-local cycles and normalization in both locales", () => {
  const en = [
    "## tangdown:Subject", "- this document is `motion` of `robot`", "## tangdown:Rules",
    ...["free", "obstacle", "noise"].map(n => "- `" + n + "` uses `" + n + "`"),
    "## tangdown:Cases", "- in case of `advance`",
    "  - Cycles are allowed.", "  - Alpha is 1.5.", "  - Exponent is 2.",
    "  1. `free` is a general rule", "  2. `obstacle` is a counter rule", "  3. `noise` is a counter rule",
    "  4. don't `free` when `obstacle`", "  5. don't `obstacle` when `noise`", "  6. don't `noise` when `obstacle`",
    "- in case of `scaled`", "  - Alpha is 1.5.", "  - Exponent is 2.",
    "  1. `free` is a general rule", "  2. `obstacle` is a counter rule", "  3. don't `free` when `obstacle`",
  ].join("\n");
  const ko = [
    "## tangdown:주제", "- 이 문서는 `robot` 의 `motion` 이다", "## tangdown:규칙",
    ...["free", "obstacle", "noise"].map(n => "- `" + n + "` 는 `" + n + "` 쓰는 규칙이다"),
    "## tangdown:사안", "- `advance` 의 경우에",
    "  - 지수는 2이다.", "  - 순환 가능하다.", "  - 알파는 1.5이다.",
    "  1. `free` 는 일반 규칙이다", "  2. `obstacle` 은 반박 규칙이다", "  3. `noise` 는 반박 규칙이다",
    "  4. `obstacle` 이면 `free` 무효다", "  5. `noise` 이면 `obstacle` 무효다", "  6. `obstacle` 이면 `noise` 무효다",
    "- `scaled` 의 경우에", "  - 알파는 1.5이다.", "  - 지수는 2이다.",
    "  1. `free` 는 일반 규칙이다", "  2. `obstacle` 은 반박 규칙이다", "  3. `obstacle` 이면 `free` 무효다",
  ].join("\n");
  expect(generate(ko)).toBe(generate(en));
  for (const bad of [
    en.replace("  - Cycles are allowed.\n", ""), en.replace("1.5", "0"),
    en.replace("counter rule", "except rule"), en.replace("4. don't `free` when `obstacle`", "4. `free` is required"),
    ko.replace("지수는 2이다.", "알파는 1이다."), ko.replace("1.5", "NaN"),
    ko.replace("  2.", "  - 지수는 2이다.\n  2."), ko.replace("- 순환", "1. 순환"),
  ]) expect(() => generate(bad)).toThrow();
  const cwd = mkdtempSync(join(tmpdir(), "tangdown-ts-"));
  symlinkSync(resolve("node_modules"), join(cwd, "node_modules"), "dir");
  writeFileSync(join(cwd, "package.json"), '{"type":"module"}');
  const dynamic = en.replace("Alpha is 1.5.", 'Alpha is ctx["tune"]["alpha"].').replace("Exponent is 2.", 'Exponent is ctx["n"].');
  const dynamicKo = ko.replace("알파는 1.5이다.", '알파는 맥락["tune"]["alpha"] 이다.').replace("지수는 2이다.", '지수는 맥락["n"] 이다.');
  expect(generate(dynamicKo)).toEqual(generate(dynamic));
  expect(() => generate(dynamic.replace('ctx["n"]','ctx[""]'))).toThrow();
  writeFileSync(join(cwd, "motion.ts"), generate(dynamic));
  execFileSync(process.execPath, [resolve("node_modules/typescript/bin/tsc"), "--strict", "--skipLibCheck",
    "--module", "NodeNext", "--target", "es2022", "motion.ts"], { cwd, timeout: 12000 });
  execFileSync(process.execPath, ["--input-type=module", "-e", `
    import assert from "node:assert/strict";
    import {cases} from "./motion.js";
    import {newContext, FuncKind} from "tangine";
    const rule = v => ({kind: FuncKind.Rule, fn: () => [v,null]});
    const local = {free:rule(1),obstacle:rule(.8),noise:rule(.4)};
    let x=.8,y=.4;
    for(let i=0;i<100;i++) { y=Math.max(0,y); [x,y]=[(1.5*.8-y*y)/(1.5+y*y),(1.5*.4-x*x)/(1.5+x*x)]; }
    for (const [name,score] of [["advance",x],["scaled",.8]]) {
      const ctx = newContext();
      if (name === "advance") {
        assert.throws(() => cases[name](ctx,local));
        ctx.set("tune",{alpha:1.5});
        for(const bad of [0,-1,"2",true,NaN,Infinity]){
          ctx.set("n",bad);
          assert.throws(() => cases[name](ctx,local));
        }
        ctx.set("n",1);
        const before=cases[name](ctx,local)[0];
        ctx.set("n",2);
        assert.notEqual(cases[name](ctx,local)[0],before);
      }
      const results=cases[name](ctx, local);
      assert.equal(results[1],null);
      assert(Math.abs(results[0]-(2/(1+score*score/1.5)-1))<1e-11);
    }
  `], {cwd,timeout:10000});
});
