import type { Context, Specs } from "tangine";

// Funcs is an object literal but not declared as a tangine Registry.
export const Funcs = {
  IsLeft: { fn: IsLeft, kind: 1 },
};

export function IsLeft(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}
