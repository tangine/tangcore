import { gen } from "./gen.js";
import { statSync } from "node:fs";
import { formatDiagnostic } from "./diagnostic.js";
import { parseDir } from "./parse-dir.js";

/** Writer is where run writes: process.stdout, process.stderr or a test buffer. */
export interface Writer {
  write(s: string): unknown;
}

const rootUsage = `Usage:
  tangdown [command]

Available Commands:
  gen         Generate TypeScript from a TANGEUL document
  check       Check TypeScript host functions (custom)
`;

const checkUsage = `Usage:
  tangdown check [command]

Available Commands:
  custom      Check TypeScript host functions (rule, do) against the function contract
`;

const customUsage = `Usage:
  tangdown check custom [PATH]
`;

const customHelp = `Check the TypeScript host functions (rule and do) under PATH against the
tangine function contract: TypeScript syntax, the export const Funcs: Registry
registration (every exported rule or do function registered, every entry an
exported rule or do function of the folder, usage valid) and the target's own
rule. Only the TypeScript compiler API parser is used: nothing is built,
imported or run.

PATH ("." when omitted) is a folder: one package folder, or a tree of them read
recursively (hidden folders and node_modules are skipped). Every folder with
non-test .ts files is a package.

The target is decided by the nearest package.json at or above PATH, with no
flag: the package named tangstd may not access a database (TSV-012 imports,
TSV-013 interface.yaml contracts); any other code is custom and may not do
I/O (TSV-011).

Every diagnostic is one line on stdout, sorted by file, line, column and
code, followed by a count:

  file:line:col: CODE [level]: message
  check N, lint M

With a check diagnostic the exit status is 1.

${customUsage}`;

/** UsageError is a mistake in the command line: exit status 2 with the usage block. */
class UsageError extends Error {
  constructor(message: string, readonly usage: string) {
    super(message);
  }
}

/** checkCustom runs check custom on path and returns the exit status. */
function checkCustom(path: string, out: Writer, err: Writer): number {
  let isDir: boolean;
  try {
    isDir = statSync(path).isDirectory();
  } catch (e) {
    err.write(`${(e as Error).message}\n`);
    return 1;
  }
  if (!isDir) {
    err.write(`${path}: not a folder\n`);
    return 1;
  }
  const diags = parseDir(path);
  let checks = 0;
  let lints = 0;
  for (const d of diags) {
    out.write(formatDiagnostic(d) + "\n");
    if (d.level === "lint") lints++;
    else checks++;
  }
  out.write(`check ${checks}, lint ${lints}\n`);
  if (checks > 0) {
    err.write(`${path}: ${checks} check diagnostics\n`);
    return 1;
  }
  return 0;
}

/** dispatch runs the command line args; usage mistakes throw UsageError. */
function dispatch(args: string[], out: Writer, err: Writer): number {
  if (args[0] === "gen") return gen(args.slice(1), out, err);
  const help = args.some((a) => a === "-h" || a === "--help");
  const flag = args.find((a) => a.startsWith("-") && a !== "-" && a !== "-h" && a !== "--help");
  const words = args.filter((a) => !a.startsWith("-") || a === "-");
  const [cmd, sub, ...rest] = words;
  const usage = cmd === undefined ? rootUsage : cmd !== "check" ? rootUsage : sub === undefined ? checkUsage : sub === "custom" ? customUsage : checkUsage;
  if (flag !== undefined) throw new UsageError(`unknown flag: ${flag}`, usage);
  if (cmd !== undefined && cmd !== "check") throw new UsageError(`unknown command ${JSON.stringify(cmd)} for "tangdown"`, rootUsage);
  if (sub !== undefined && sub !== "custom") throw new UsageError(`unknown command ${JSON.stringify(sub)} for "tangdown check"`, checkUsage);
  if (sub === undefined) {
    out.write(usage);
    return 0;
  }
  if (help) {
    out.write(customHelp);
    return 0;
  }
  if (rest.length > 1) throw new UsageError(`accepts at most 1 arg(s), received ${rest.length}`, customUsage);
  return checkCustom(rest[0] ?? ".", out, err);
}

/**
 * run runs tangdown on args (without the program name), writing command
 * output to out and errors to err, and returns the exit status: 0 on
 * success (lint only included), 1 for a check diagnostic or a PATH that
 * cannot be read, 2 for a usage mistake, 3 for an internal error (a bug).
 */
export function run(args: string[], out: Writer, err: Writer): number {
  try {
    return dispatch(args, out, err);
  } catch (e) {
    if (e instanceof UsageError) {
      err.write(`Error: ${e.message}\n${e.usage}`);
      return 2;
    }
    err.write(`tangdown: internal error (please report this bug): ${e instanceof Error ? (e.stack ?? e.message) : String(e)}\n`);
    return 3;
  }
}
