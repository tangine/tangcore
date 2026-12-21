import type { Context, Specs } from "tangine";

// A syntax error leaves the whole file out: its unregistered rule is not reported.
export function IsBroken(ctx: Context, specs: Specs): [number, unknown] {
  return [1, (ctx, specs];
}
