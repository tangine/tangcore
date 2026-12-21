import * as t from "tangine";

function score(n: number): number {
  return n > 3 ? 1 : -1;
}

export function IsLong(ctx: t.Context, specs: t.Specs): [number | boolean, unknown] {
  return [score(Number(ctx !== undefined) + Number(specs !== undefined)), null];
}
