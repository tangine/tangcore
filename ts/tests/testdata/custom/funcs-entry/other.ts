import type { Context, Specs } from "toulmin";

export function Other(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function Sibling(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}
