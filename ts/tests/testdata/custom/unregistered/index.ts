import { FuncKind, type Context, type Registry, type Specs } from "tangine";

export const Funcs: Registry = {
  IsIn: { fn: IsIn, kind: FuncKind.Rule },
};

export function IsIn(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function IsOut(ctx: Context, specs: Specs): [boolean, unknown] {
  return [ctx === specs, null];
}

function hidden(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

export { hidden as Shown };
