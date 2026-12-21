import type { Context, Registry, Specs } from "tangine";

function make(): Registry {
  return {};
}

// Funcs is not an object literal: its names are unknown, so IsLeft is not reported as unregistered.
export const Funcs: Registry = make();

export function IsLeft(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}
