import type { Context, Specs } from "toulmin";

// Dup is exported by a.ts too; local is file scoped, so it may repeat.
export function Dup(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

function local(): number {
  return 2;
}

export const other = local();
