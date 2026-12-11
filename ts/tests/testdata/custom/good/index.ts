// A custom package that follows the function contract: every exported rule
// and do is registered, usage is a literal or a const bound to one, kind
// is FuncKind or a const bound to it, and a rule may live in another file.
import { FuncKind, specsSet, type Context, type Registry, type Specs } from "toulmin";
import { join } from "node:path";
import { IsLong } from "./rules.js";

export { IsLong } from "./rules.js";

const rule = FuncKind.Rule;
const nameIn = `in:
  name: string
`;

export function IsShort(ctx: Context, specs: Specs): [number, unknown] {
  return [ctx === undefined || specs === undefined ? 0 : 1, null];
}

export async function Greet(ctx: Context, specs: Specs): Promise<void> {
  specsSet(ctx, specs, "greeting", join("hello", "world"));
}

export function Noop(ctx: Context, specs: Specs): void {
  void ctx;
  void specs;
}

/** helper is exported but not a rule or do: it takes a third parameter. */
export function helper(ctx: Context, specs: Specs, name: string): string {
  return String(ctx) + String(specs) + name;
}

export const Funcs: Registry = {
  IsShort: { fn: IsShort, kind: rule, usage: nameIn },
  IsLong: { fn: IsLong, kind: FuncKind.Rule, usage: "in:\n  \"*\": any\n" },
  "Greet": {
    fn: Greet,
    kind: FuncKind.Do,
    usage: `in:
  name: string
out:
  greeting: string
`,
  },
  Noop: { fn: Noop, kind: FuncKind.Do },
};
