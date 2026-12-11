import type { Context, Specs } from "toulmin";

export function Dup(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

function local(): number {
  return 1;
}

const twice = 1;
let twice = 2;

export const used = local() + twice;
