import { FuncKind, type Context, type Registry, type Specs } from "toulmin";

const more: Registry = {};
const usageName = "in";
const notString = 3;

export const Funcs: Registry = {
  ...more,
  NotLiteral: more.x,
  NotKeyed: { ...more.x },
  Unknown: { fn: Unknown, kind: FuncKind.Rule, note: "x" },
  NoKind: { fn: NoKind },
  BadKind: { fn: BadKind, kind: 1 },
  InvalidKind: { fn: InvalidKind, kind: FuncKind.Invalid },
  UsageCall: { fn: UsageCall, kind: FuncKind.Rule, usage: String(usageName) },
  UsageConst: { fn: UsageConst, kind: FuncKind.Rule, usage: notString },
};

export function Unknown(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function NoKind(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function BadKind(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function InvalidKind(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function UsageCall(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function UsageConst(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}
