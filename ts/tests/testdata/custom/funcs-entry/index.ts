import { FuncKind, type Context, type Registry, type Specs } from "tangine";
import { slugify } from "some-lib";
import { Other as Renamed, Sibling } from "./other.js";

export const Funcs: Registry = {
  NoFn: { kind: FuncKind.Rule },
  Arrow: { fn: (ctx: Context, specs: Specs): [number, unknown] => [ctx === specs ? 1 : 0, null], kind: FuncKind.Rule },
  Key: { fn: IsRight, kind: FuncKind.Rule },
  Missing: { fn: Missing, kind: FuncKind.Do },
  slugify: { fn: slugify, kind: FuncKind.Do },
  Hidden: { fn: Hidden, kind: FuncKind.Rule },
  Generic: { fn: Generic, kind: FuncKind.Rule },
  Value: { fn: Value, kind: FuncKind.Do },
  Neither: { fn: Neither, kind: FuncKind.Rule },
  Renamed: { fn: Renamed, kind: FuncKind.Rule },
  Sibling: { fn: Sibling, kind: FuncKind.Rule },
  IsRight: { fn: IsRight, kind: FuncKind.Do },
};

function Hidden(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}

export function Generic<T>(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null as T];
}

export function Value(ctx: Context, specs: Specs): unknown {
  return ctx === specs;
}

export function Neither(ctx: Context, specs: Specs): number {
  return ctx === specs ? 1 : 0;
}

export function IsRight(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === specs ? 1 : 0, null];
}
