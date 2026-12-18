import { existsSync, readdirSync, readFileSync, writeFileSync, mkdirSync, statSync } from "node:fs";
import { basename, join, dirname, resolve } from "node:path";
import { detectCycle } from "toulmin";
import { interval, readSections, specs, type Line } from "./tangeul.js";
import type { Writer } from "./main.js";

const q = (s: string) => JSON.stringify(s).replaceAll("\u2028", "\\u2028").replaceAll("\u2029", "\\u2029");
const required = /^`([^`]+)` (?:is required(?: as `[^`]+`)?|(?:은|는) 필수다)$/;

function unique<T>(map: Map<string, T>, key: string, value: T): void {
  if (map.has(key)) throw new Error("duplicate declaration: " + key);
  map.set(key, value);
}

function percent(text: string, limit = 100): number {
  if (+text > limit) throw new Error("invalid percentage");
  return +text / 100;
}

function rates(lines: Line[], base: number): string[] {
  if (!lines.length) return [];
  const values = new Map<string, number>();
  for (const line of lines) {
    const rate = /^틱을 반복할 *수록 (\d+)% (약화|강화|회복)한다\.$/.exec(line.text);
    const bound = /^(최소|최대) (\d+)%까지\.?$/.exec(line.text);
    if (!line.property || line.children.length || (!rate && !bound)) throw new Error("invalid tick rate");
    unique(values, rate ? rate[2] : bound![1], percent(rate ? rate[1] : bound![2], bound?.[1] === "최대" ? 200 : 100));
  }
  const grow = values.has("강화"), decay = values.has("약화");
  if (grow && decay) throw new Error("conflicting tick rates");
  if (values.has("최소") && (!decay || values.get("최소")! > base)) throw new Error("invalid force floor");
  if (values.has("최대") && (!grow || values.get("최대")! < base)) throw new Error("invalid force ceiling");
  return [grow ? "strengthen" : "weaken", String(values.get(grow ? "강화" : "약화") ?? 0),
    String(values.get("회복") ?? 0), String(values.get(grow ? "최대" : "최소") ?? (grow ? 2 : 0))];
}

function caseOptions(lines: Line[], ko: boolean) {
  const opts = new Map<string, string>();
  for (const line of lines) {
    if (!line.property) break;
    const retention = ko && /^이전 *판정을 (\d+)% 유지한다\.$/.exec(line.text);
    if (retention) {
      unique(opts, "retention", String(percent(retention[1])));
      continue;
    }
    if (line.text === (ko ? "순환 가능하다." : "Cycles are allowed.")) {
      unique(opts, "method", "EvalMethod.Recursive");
      continue;
    }
    const match = (ko
      ? /^(알파는|지수는) (?:(\d+(?:\.\d+)?)|맥락\["([^"]+)"\](?:\["([^"]+)"\])?) ?이다\.$/
      : /^(Alpha|Exponent) is (?:(\d+(?:\.\d+)?)|ctx\["([^"]+)"\](?:\["([^"]+)"\])?)\.$/
    ).exec(line.text);
    if (!match || (match[2] !== undefined && (!Number.isFinite(+match[2]) || +match[2] <= 0)))
      throw new Error("invalid case property at line " + line.line);
    const value = match[3] === undefined ? String(+match[2])
      : "caseNumber(ctx, " + q(match[3]) + (match[4] === undefined ? "" : ", " + q(match[4])) + ")";
    unique(opts, ["알파는", "Alpha"].includes(match[1]) ? "alpha" : "n", value);
  }
  return opts;
}

function validateClaim(name: string, roles: Map<string, string>, attacks: Map<string, string[]>) {
  const terminals = [...roles.keys()].filter(id => !attacks.has(id));
  if (terminals.length !== 1 || roles.get(terminals[0]) !== "general") {
    throw new Error(name + ": expected one terminal general claim");
  }
  const reverse = new Map<string, string[]>();
  for (const [from, targets] of attacks) {
    for (const to of targets) {
      if (!reverse.has(to)) reverse.set(to, []);
      reverse.get(to)!.push(from);
    }
  }
  function ancestors(id: string) {
    const seen = new Set<string>(reverse.get(id));
    for (const key of seen) for (const parent of reverse.get(key) ?? []) seen.add(parent);
    return seen;
  }
  if (ancestors(terminals[0]).size !== roles.size - 1) throw new Error(name + ": cycle without claim exit");
  for (const [id, role] of roles) {
    if (role === "except" && ancestors(id).has(id)) throw new Error(name + ": exception cycle");
  }
}

function weight(text: string): number {
  if (!/^(?:0|1)(?:\.\d{1,4})?$/.test(text) || +text > 1) throw new Error("invalid weight " + text);
  return +text;
}

function declaration(item: Line): [string, string, string] {
  const en = /^`([^`]+)` uses (`[^`]+`(?:\.`[^`]+`)?)(?: with (.+))?$/.exec(item.text);
  if (en) return [en[1], en[2], en[3] ?? ""];
  const ko = /^`([^`]+)` [은는] (?:(.+) [을를] 기준으로 하는 )?(`[^`]+`(?:\.`[^`]+`)?) 쓰는 규칙이다$/.exec(item.text);
  if (ko) return [ko[1], ko[3], ko[2] ?? ""];
  throw new Error("invalid rule at line " + item.line);
}

function node(text: string) {
  const en = /^`([^`]+)` is an? (general|counter|except) rule(?: checking `([^`]+)`(?: for (all|any) `([^`]+)` in ctx\["([^"]+)"\])?)?(?: qualified ([\d.]+))?(?:, level (fail|review))?$/.exec(text);
  if (en) return { name: en[1], role: en[2], sub: en[3], mode: en[4], item: en[5], list: en[6], qualifier: en[7], level: en[8] };
  const ko = /^`([^`]+)` [은는] (?:(?:맥락\["([^"]+)"\] 의 (?:(모든) `([^`]+)` [이가]|`([^`]+)` 중 하나라도) )?`([^`]+)` 판정 쓰는 )?(?:가중치 ([\d.]+) ?의,? )?(?:(실패|검토)를 보고하는 )?(일반|반박|예외) 규칙이다$/.exec(text);
  if (!ko) throw new Error("invalid case statement: " + text);
  return { name: ko[1], list: ko[2], mode: ko[3] ? "all" : ko[5] ? "any" : "", item: ko[4] || ko[5],
    sub: ko[6], qualifier: ko[7], level: ko[8] === "실패" ? "fail" : ko[8] ? "review" : "",
    role: ko[9] === "일반" ? "general" : ko[9] === "반박" ? "counter" : "except" };
}

function edge(text: string) {
  const reverse = /^(?:don't|do not) `([^`]+)` when `([^`]+)`$/.exec(text);
  if (reverse) return [reverse[2], reverse[1], "attacks", ""];
  const ko = /^`([^`]+)` (?:이?면 `([^`]+)` 무효다|`([^`]+)` [을를] ([\d.]+) ?의 세기로 공격한다|`([^`]+)` [을를] 배제한다)$/.exec(text);
  if (ko) return [ko[1], ko[2] || ko[3] || ko[5], ko[5] ? "supersedes" : "attacks", ko[4]];
  const en = /^`([^`]+)` (?:attacks `([^`]+)` with force ([\d.]+)|supersedes `([^`]+)`)$/.exec(text);
  if (en) return [en[1], en[2] || en[4], en[4] ? "supersedes" : "attacks", en[3]];
}

function action(text: string) {
  const en = /^do (`[^`]+`(?:\.`[^`]+`)?)( once)?(?: with (\{.*?\}))?(?: into (\{.*\}))?(?: (when|unless) `([^`]+)`(?: if (at least|above|less than|at most) (\d+)% certain)?)?$/.exec(text);
  if (en) return { fn: en[1], once: en[2], inputs: en[3], outputs: en[4], unless: en[5] === "unless", gate: en[6], op: en[7], percent: en[8] };
  const ko = /^(?:`([^`]+)` (?:(?:[이가] )?(아니면)|이?면|확신 (\d+)% (이상이면|초과면|미만이면|이하면)) )?(한 번만 )?(?:(\{.*\}) (?:으)?로 )?(`[^`]+`(?:\.`[^`]+`)?) (?:한다|해서 (\{.*\}) 에 쓴다)$/.exec(text);
  if (!ko) throw new Error("invalid do statement: " + text);
  return { fn: ko[7], once: ko[5], inputs: ko[6], outputs: ko[8], unless: !!ko[2], gate: ko[1], op: ko[4], percent: ko[3] };
}

interface Binding {
  module?: string;
  name: string;
}
interface Document {
  file: string;
  subject: string;
  packageName: string;
  sections: Map<string, Line[]>;
  imports: Map<string, string>;
  rules: Map<string, [Binding, string[]]>;
  cases: Map<string, Line[]>;
  provides: Map<string, Line[]>;
}

// Resolve a rule against the aliases of the document declaring it, even
// when another document in the package later uses that rule.
function binding(imports: Map<string, string>, ref: string): Binding {
  const names = [...ref.matchAll(/`([^`]+)`/g)].map(m => m[1]);
  if (names.length === 1) return { name: names[0] };
  const module = imports.get(names[0]);
  if (!module) throw new Error("unknown import " + names[0]);
  return { module, name: names[1] };
}

function parseDocument(file: string, source: string): Document {
  const sections = readSections(source);
  const subjectLine = sections.get("Subject")![0].text;
  const pair = [...subjectLine.matchAll(/`([^`]+)`/g)].map(m => m[1]);
  const [subject, packageName] = subjectLine.startsWith("이 문서는") ? pair.reverse() : pair;
  const imports = new Map<string, string>(), rules = new Map<string, [Binding, string[]]>();
  const cases = new Map<string, Line[]>(), provides = new Map<string, Line[]>();
  const definitions = new Map<string, string>();
  for (const { text } of sections.get("See") ?? []) {
    const m = /^see `([^`]+)` from `([^`]+)`$/.exec(text) ?? /^`([^`]+)` [은는] `([^`]+)` 에서 참조한다$/.exec(text);
    if (!m) throw new Error("invalid reference " + text);
    unique(imports, m[1], m[2]);
  }
  for (const { text } of sections.get("Definitions") ?? []) {
    const m = /^`([^`]+)` means (.+)$/.exec(text) ?? /^`([^`]+)` [은는] (.+) [을를] 뜻한다$/.exec(text);
    if (!m) throw new Error("unsupported definition " + text);
    const value = JSON.parse(m[2]);
    if (Array.isArray(value) && value.every(item => typeof item === "string")) {
      unique(definitions, m[1], `new StringListSpec(${q(m[1])}, ${JSON.stringify(value)})`);
    } else if (typeof value === "string" || typeof value === "boolean" || Number.isFinite(value)) {
      unique(definitions, m[1], `new InSpec({ name: ${q(m[1])}, value: ${JSON.stringify(value)} })`);
    } else throw new Error("unsupported definition " + text);
  }
  for (const line of sections.get("Rules") ?? []) {
    const [name, fn, block] = declaration(line);
    const args: string[] = [];
    if (block) {
      let rest = block;
      while (rest.startsWith("`")) {
        const m = /^`([^`]+)`(?: (?:and|그리고) |$)/.exec(rest);
        if (!m || !definitions.has(m[1])) throw new Error("invalid definition reference " + rest);
        args.push(definitions.get(m[1])!);
        rest = rest.slice(m[0].length);
      }
      if (rest) args.push(...specs(rest));
    }
    unique(rules, name, [binding(imports, fn), args]);
  }
  for (const { text, children } of sections.get("Cases") ?? []) {
    const m = /^in case of `([^`]+)`$/.exec(text) ?? /^`([^`]+)` 의 경우에$/.exec(text);
    if (!m) throw new Error("invalid case " + text);
    unique(cases, m[1], children);
  }
  for (const { text, children } of sections.get("Provides") ?? []) {
    const m = /^provides `([^`]+)`$/.exec(text) ?? /^`([^`]+)` [을를] 한다면$/.exec(text);
    if (!m) throw new Error("invalid endpoint " + text);
    unique(provides, m[1], children);
  }
  return { file, subject, packageName, sections, imports, cases, rules, provides };
}

export function generate(source: string): string {
  return generatePackage([parseDocument("", source)])[0].code;
}

function generatePackage(docs: Document[]) {
  const subjects = new Map<string, Document>();
  const owners = new Map<string, Document>();
  const endpoints = new Map<string, Document>();
  const rules = new Map<string, [Binding, string[]]>();
  const dependencies = new Map<string, string[]>();
  for (const doc of docs) {
    if (doc.packageName !== docs[0].packageName) throw new Error("mixed packages: " + doc.file);
    unique(subjects, doc.subject, doc);
    for (const name of doc.cases.keys()) unique(owners, name, doc);
    for (const name of doc.provides.keys()) unique(endpoints, name, doc);
    for (const [name, rule] of doc.rules) unique(rules, name, rule);
  }
  const outputs = docs.map(doc => {
    try { return { file: doc.file, code: renderDocument(doc, rules, owners, dependencies) }; }
    catch (error) {
      if (!doc.file) throw error;
      throw new Error(basename(doc.file) + ": " + (error as Error).message);
    }
  });
  const cycle = detectCycle(dependencies);
  if (cycle) throw new Error("checking: " + cycle.message);
  return outputs;
}

function renderDocument(doc: Document, rules: Document["rules"], owners: Map<string, Document>,
  dependencies: Map<string, string[]>): string {
  const { cases, provides, sections } = doc;
  const modules = new Map<string, string>(), siblings = new Map<string, string>();
  const header = [
    "// Generated by tango gen. Do not edit.",
    'import { tick, type EvalOption, EvalMethod, Graph, MapContext, InSpec, OutSpec, CtxRef, StringListSpec, FuncKind, type Context, type Registry, type RuleFunc } from "toulmin";',
  ];
  const out = [runtime];
  function host(ref: Binding, kind: "Rule" | "Do") {
    let registry = "local";
    if (ref.module) {
      if (!modules.has(ref.module)) {
        const id = "pkg" + modules.size;
        modules.set(ref.module, id);
        header.push(`import { Funcs as ${id} } from ${q(ref.module)};`);
      }
      registry = modules.get(ref.module)!;
    }
    return `lookup(${registry}, ${q(ref.name)}, FuncKind.${kind})`;
  }
  function caseRef(name: string): string {
    const owner = owners.get(name);
    if (!owner) throw new Error("unknown case " + name);
    if (owner === doc) return ids.get(name)!;
    if (!siblings.has(owner.file)) {
      const id = "sibling" + siblings.size;
      const path = "./" + basename(owner.file).replace(/\.tango\.md$/, ".js");
      siblings.set(owner.file, id);
      header.push(`import { cases as ${id} } from ${q(path)};`);
    }
    return `${siblings.get(owner.file)}[${q(name)}]`;
  }
  const ids = new Map([...cases.keys()].map((k, i) => [k, "case" + i]));
  for (const [name, lines] of cases) {
    const nodes = new Map<string, string>();
    const edges: string[][] = [];
    const deps: string[] = [];
    dependencies.set(name, deps);
    const id = ids.get(name)!;
    out.push(`function ${id}(ctx: Context, local?: Registry): ReturnType<Graph["evaluate"]>;`,
      `function ${id}(ctx: Context, local: Registry, plan: true): [Graph, EvalOption];`,
      `function ${id}(ctx: Context, local: Registry = {}, plan = false): ReturnType<Graph["evaluate"]> | [Graph, EvalOption] {`,
      `  const g = new Graph(${q(name)});`);
    const opts = caseOptions(lines, sections.get("Subject")![0].text.startsWith("이 문서는"));
    const roles = new Map<string, string>();
    let general = false;
    for (const line of lines) {
      const signed = /^`([^`]+)` 이?면 `([^`]+)` (?:[을를] )?(\d+)% (지지|반박)한다$/.exec(line.text);
      const e = signed ? [signed[1], signed[2], signed[4] === "지지" ? "supports" : "attacks", String(percent(signed[3]))] : edge(line.text);
      if (line.children.length && (!e || e[2] === "supersedes")) throw new Error("nested case statement at line " + line.line);
      if (line.property) continue;
      const req = required.exec(line.text);
      if (req) { out.push("  // requires " + q(req[1])); continue; }
      const chain = /^supersede in order: (.+)$/.exec(line.text) ?? /^(.+) 순서로 배제한다$/.exec(line.text);
      if (chain) {
        if (!/^`[^`]+`(?:\s*>\s*`[^`]+`){2,}$/.test(chain[1])) throw new Error("invalid priority chain");
        const order = [...chain[1].matchAll(/`([^`]+)`/g)].map(m => m[1]);
        for (const [i, from] of order.entries()) {
          for (const to of order.slice(i + 1)) edges.push([from, to, "supersedes", ""]);
        }
        continue;
      }
      if (e) { edges.push([...e, ...rates(line.children, weight(e[3] || "1"))]); continue; }
      const n = node(line.text);
      if (n.level) throw new Error("reporting level is unsupported at line " + line.line);
      const id = "n" + nodes.size;
      unique(nodes, n.name, id);
      roles.set(n.name, n.role);
      const method = n.role === "general" ? "rule" : n.role;
      general ||= method === "rule";
      let body: string;
      let args: string[] = [];
      if (n.sub) {
        if (rules.has(n.name)) throw new Error("checking node conflicts with rule " + n.name);
        deps.push(n.sub);
        body = `c => ${caseRef(n.sub)}(c, local)`;
      } else {
        const binding = rules.get(n.name) ?? [{ name: n.name }, []] as [Binding, string[]];
        args = binding[1];
        out.push(`  const f${id} = ${host(binding[0], "Rule")} as RuleFunc;`);
        body = `(c, s) => f${id}(c, s)`;
      }
      let expr = `  const ${id} = g.${method}(${body})`;
      for (const sp of args) expr += ".with(" + sp + ")";
      if (n.item === "judgments") throw new Error("judgments is read-only");
      if (n.mode) expr += `.${n.mode}(${q(n.list)}, ${q(n.item)})`;
      if (n.qualifier) expr += `.qualifier(${weight(n.qualifier)})`;
      out.push(expr + ";");
    }
    if (!general) throw new Error("missing general rule in " + name);
    const attacks = new Map<string, string[]>(), supersedes = new Map<string, string[]>();
    for (const [from, to, method, force, op, ...params] of edges) {
      const graph = method === "supersedes" ? supersedes : attacks;
      const targets = graph.get(from) ?? [];
      if (targets.includes(to)) throw new Error("duplicate edge " + from + " -> " + to);
      targets.push(to);
      graph.set(from, targets);
      if (!nodes.has(from) || !nodes.has(to) || (from === to && !opts.has("method"))) throw new Error("invalid edge " + from + " -> " + to);
      out.push(`  ${nodes.get(from)}.${method}(${nodes.get(to)}${force ? ", " + weight(force) : ""});`);
      if (op) out.push(`  ${nodes.get(from)}.${op}(${nodes.get(to)}, ${params.join(", ")});`);
    }

    const cycle = detectCycle(supersedes) ?? (opts.has("method") ? null : detectCycle(attacks));
    if (cycle) throw new Error(name + ": " + cycle.message);
    validateClaim(name, roles, attacks);
    const args = ["method", "alpha", "n", "retention"].filter(k => opts.has(k)).map(k => k + ": " + opts.get(k));
    out.push("  if (plan) return [g, { " + args.join(", ") + " }];");
    out.push(args.length ? "  return g.evaluate(ctx, { " + args.join(", ") + " });" : "  return g.evaluate(ctx);", "}");
  }
  const systems = new Map<string, { limit: number; claims: string[]; stops: string[] }>();
  if (sections.get("Systems")?.length === 0) throw new Error("empty systems section");
  for (const { text, children } of sections.get("Systems") ?? []) {
    const head = /^`([^`]+)` 시스템은 최대 (\d+)틱 동안$/.exec(text) ?? /^System `([^`]+)` runs for at most (\d+) ticks$/.exec(text);
    if (!head || !Number.isSafeInteger(+head[2]) || +head[2] < 1) throw new Error("invalid system declaration");
    const claims: string[] = [], stops: string[] = [];
    for (const step of children) {
      const claim = /^`([^`]+)` 판정한다$/.exec(step.text) ?? /^judge `([^`]+)`$/.exec(step.text);
      const stop = /^`([^`]+)` 이?면 종료한다$/.exec(step.text) ?? /^stop if `([^`]+)`$/.exec(step.text);
      if (step.children.length || (!stop && (!claim || stops.length))) throw new Error("invalid system step");
      const name = (claim ?? stop)![1];
      if (!owners.has(name) || claims.includes(name) || stops.includes(name)) throw new Error("missing or repeated system case");
      (claim ? claims : stops).push(name);
    }
    if (!claims.length || !stops.length) throw new Error("expected system claims and stops");
    unique(systems, head[1], { limit: +head[2], claims, stops });
  }
  out.push("export const cases = {");
  for (const [name, id] of ids) out.push(`  [${q(name)}]: ${id},`);
  out.push("};", "export const provides = {");
  function steps(lines: Line[], indent: string, internal = false) {
    const emit = (s: string) => out.push(indent + s);
    const cached = new Map<string, string>();
    for (const { text, children, line } of lines) {
      const en = /^for each `([^`]+)` in ctx\["([^"]+)"\]$/.exec(text);
      const ko = /^맥락\["([^"]+)"\] 의 (?:각|모든) `([^`]+)` 에 대하여$/.exec(text);
      if (internal && (en || ko || required.test(text))) throw new Error("Internal only accepts do at line " + line);
      if (en || ko) {
        if ((en?.[1] ?? ko![2]) === "judgments") throw new Error("judgments is read-only");
        if (!children.length) throw new Error("empty loop at line " + line);
        emit(`await each(ctx, ${q(en?.[2] ?? ko![1])}, ${q(en?.[1] ?? ko![2])}, async ctx => {`);
        steps(children, indent + "  ");
        emit("});");
        continue;
      }
      if (children.length) throw new Error("unexpected body at line " + line);
      const req = required.exec(text);
      if (req) { emit(`requireField(ctx, ${q(req[1])});`); continue; }
      const run = /^`([^`]+)` 시스템을 실행한다$/.exec(text) ?? /^execute system `([^`]+)`$/.exec(text);
      if (run) {
        const system = systems.get(run[1]);
        if (!system) throw new Error("unknown system " + run[1]);
        const { limit, claims, stops } = system;
        const plans = [...claims, ...stops].map(n => caseRef(n) + "(ctx, local, true)");
        emit(`for (let i = 0; i < ${limit}; i++) {`);
        emit(`  const plans = [${plans.join(", ")}];`);
        emit("  const graphs = plans.map(([g]) => g);");
        emit("  const options = Object.fromEntries(plans.map(([g, opt]) => [g.name, opt]));");
        emit(`  const stops = tick(ctx, graphs.slice(0, ${claims.length}), graphs.slice(${claims.length}), options);`);
        emit("  if (Object.values(stops).some(r => r.verdict > 0)) break;");
        emit("}");
        cached.clear();
        continue;
      }
      const a = action(text);
      const conditions: string[] = [];
      if (a.gate) {
        if (!cached.has(a.gate)) {
          const v = "v" + line;
          cached.set(a.gate, v);
          emit(`const [${v}] = ${caseRef(a.gate)}(ctx, local);`);
        }
        const v = cached.get(a.gate)!;
        conditions.push(v + (a.unless ? " <= 0" : " > 0"));
        if (a.op) {
          if (a.unless || +a.percent > 100) throw new Error("invalid certainty at line " + line);
          const op = ["above","초과면"].includes(a.op) ? ">" : ["at most","이하면"].includes(a.op) ? "<=" :
            ["less than","미만이면"].includes(a.op) ? "<" : ">=";
          conditions.push(`${v} ${op} ${+a.percent / 50 - 1}`);
        }
      }
      if (a.once) conditions.push(`!marked(ctx, ${line})`);
      if (conditions.length) emit(`if (${conditions.join(" && ")}) {`);
      const tab = conditions.length ? "  " : "";
      const args = [...(a.inputs ? specs(a.inputs) : []), ...(a.outputs ? specs(a.outputs, true) : [])];
      emit(`${tab}await ${host(binding(doc.imports, a.fn), "Do")}(ctx, [${args.join(", ")}]);`);
      if (a.once) emit(`  marked(ctx, ${line}, true);`);
      if (conditions.length) emit("}");
    }
  }
  for (const [name, lines] of provides) {
    out.push(`  async [${q(name)}](ctx: Context, local: Registry = {}): Promise<void> {`);
    steps(lines, "    ");
    out.push("  },");
  }
  out.push("};", "export const internal = [");
  for (const { text, children, line } of sections.get("Internal") ?? []) {
    const on = /^on (.+)$/.exec(text) ?? /^(.+) 발생 시$/.exec(text);
    if (on) {
      if (!/^(?:[^\s`]+|`[^`]+`(?:\.(?:`[^`]+`|complete))?)$/.test(on[1])) throw new Error("invalid event " + on[1]);
      out.push(`  { event: ${q(on[1])}, async run(ctx: Context, local: Registry = {}): Promise<void> {`);
      steps(children, "    ", true);
      out.push("  } },");
      continue;
    }
    const every = /^every (\S+)(?: until `([^`]+)`)?$/.exec(text) ?? /^매 (\S+)마다,?(?: `([^`]+)` 까지)?$/.exec(text);
    if (!every) throw new Error("invalid trigger at line " + line);
    const duration = interval(every[1]), until = every[2];
    out.push(`  { interval: ${duration}, async run(ctx: Context, local: Registry = {}, signal?: AbortSignal): Promise<void> {`,
      "    const tick = async () => {");
    steps(children, "      ", true);
    out.push("    };",
      `    let next = Date.now() + ${duration};`,
      "    while (!signal?.aborted) {",
      "      await new Promise<void>(resolve => {",
      "        const done = () => { clearTimeout(timer); signal?.removeEventListener('abort', done); resolve(); };",
      "        const timer = setTimeout(done, Math.max(0, next - Date.now()));",
      "        signal?.addEventListener('abort', done, { once: true });",
      "      });",
      "      if (signal?.aborted) return;",
      `      next = Math.max(next + ${duration}, Date.now());`);
    if (until) out.push(`      try { if (${caseRef(until)}(ctx, local)[0] > 0) return; } catch { /* failed judgment cannot end the loop */ }`);
    out.push("      try { await tick(); } catch { /* a failed action ends only this tick */ }", "    }", "  } },");
  }
  out.push("] as const;", "");
  return [...header, ...out].join("\n");
}

const runtime = `
function lookup(registry: Registry, name: string, kind: FuncKind) {
  if (!Object.hasOwn(registry, name) || registry[name].kind !== kind) throw new Error("invalid host function " + name);
  return registry[name].fn;
}
function caseNumber(ctx: Context, key: string, sub?: string): number {
  let v: unknown = ctx.get(key);
  if (sub !== undefined) {
    v = v instanceof Map ? v.get(sub) :
      v !== null && typeof v === "object" && Object.hasOwn(v, sub) ? (v as Record<string, unknown>)[sub] : undefined;
  }
  if (typeof v !== "number" || !Number.isFinite(v) || v <= 0)
    throw new Error("expected a finite positive case option at " + key + (sub ? "." + sub : ""));
  return v;
}
function requireField(ctx: Context, name: string) {
  if (ctx.get(name) == null) throw new Error("required field missing: " + name);
}
const once = new WeakMap<Context, Set<string>>();
const positions = new WeakMap<Context, { root: Context; path: string }>();
function marked(ctx: Context, line: number, save = false) {
  const { root, path } = positions.get(ctx) ?? { root: ctx, path: "" };
  const key = line + path;
  if (!once.has(root)) once.set(root, new Set());
  if (save) once.get(root)!.add(key);
  return once.get(root)!.has(key);
}
// Keep explicit undefined bindings local and judgment publication engine-only.
class ItemContext extends MapContext {
  private readonly keys = new Set<string>();
  constructor(private readonly parent: Context) { super(); }

  override get(key: string): unknown {
    const value = super.get(key);
    return value !== undefined || this.keys.has(key) ? value : this.parent.get(key);
  }

  override set(key: string, value: unknown): void {
    if (key === "judgments") return;
    this.keys.add(key);
    super.set(key, value);
  }
}

async function each(parent: Context, list: string, item: string, body: (ctx: Context) => Promise<void>) {
  const values = parent.get(list);
  if (!Array.isArray(values)) throw new Error("each: expected array " + list);
  for (const [index, value] of values.entries()) {
    const child = new ItemContext(parent);
    child.set(item, value);
    try {
      const { root, path } = positions.get(parent) ?? { root: parent, path: "" };
      positions.set(child, { root, path: path + "[" + index + "]" });
      await body(child);
    } catch (cause) { throw new Error("each " + list + "[" + index + "]: " + cause, { cause }); }
  }
}
`;

export function gen(args: string[], out: Writer, err: Writer): number {
  const usage = "Usage: tango gen PATH [-t ts] [-o OUT]\n";
  let path = "", target = "ts", output = "";
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg === "--help" || arg === "-h") { out.write(usage); return 0; }
    if (arg === "-t" || arg === "--target") target = args[++i];
    else if (arg === "-o" || arg === "--out") output = args[++i];
    else if (!path && !arg.startsWith("-")) path = arg;
    else { err.write(usage); return 2; }
  }
  if (!path || target !== "ts" || output === undefined) { err.write(usage); return 2; }
  try {
    const folder = statSync(path).isDirectory();
    if (folder && (!output || output === "-" || output.endsWith(".ts"))) {
      err.write("directory input requires -o DIRECTORY\n");
      return 2;
    }
    const files = folder ? readdirSync(path, { withFileTypes: true })
      .filter(e => e.isFile() && e.name.endsWith(".tango.md")).map(e => join(path, e.name)).sort() : [path];
    if (!files.length) throw new Error("no .tango.md documents");
    // Parse and validate every document before writing the first output.
    const generated = generatePackage(files.map(file => {
      try { return parseDocument(file, readFileSync(file, "utf8")); }
      catch (e) { throw new Error(basename(file) + ": " + (e as Error).message); }
    }));
    for (const { file, code } of generated) {
      if (!output || output === "-") { out.write(code); continue; }
      const directory = folder || !output.endsWith(".ts") || (existsSync(output) && statSync(output).isDirectory());
      const dest = directory ? join(output, basename(file).replace(/(?:\.tango)?\.md$/, "") + ".ts") : output;
      if (resolve(dest) === resolve(file)) throw new Error("output must differ from input");
      mkdirSync(dirname(dest), { recursive: true });
      writeFileSync(dest, code);
    }
    return 0;
  } catch (error) { err.write(path + ": " + (error as Error).message + "\n"); return 1; }
}
