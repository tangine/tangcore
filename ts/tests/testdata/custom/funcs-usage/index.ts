import { FuncKind, type Context, type Registry, type Specs } from "toulmin";

export const Funcs: Registry = {
  BadName: { fn: BadName, kind: FuncKind.Rule, usage: "in:\n  Bad_Name: string\n" },
  RuleOut: { fn: RuleOut, kind: FuncKind.Rule, usage: "out:\n  result: string\n" },
  TwoWild: { fn: TwoWild, kind: FuncKind.Do, usage: "in:\n  \"*\": any\n  name: string\n" },
  BadTop: { fn: BadTop, kind: FuncKind.Do, usage: "args:\n  name: string\n" },
  Good: { fn: Good, kind: FuncKind.Do, usage: "in:\n  \"*\": any\nout:\n  result-id: string\n" },
};

export function BadName(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function RuleOut(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function TwoWild(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

export function BadTop(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

export function Good(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}
