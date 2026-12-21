import type { Context, Specs } from "tangine";

// No Funcs: the package registers nothing, so its exported do is reported.
export function Run(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}
