# tango (TypeScript) — `gen`, `check custom`

A TypeScript port of Go's `tango check custom`. It checks that TypeScript
host functions (rule and do) are written to the toulmin/ts function
contract. It has two uses: checking tangostd/ts, and checking your own
custom functions.

It reads source with the TypeScript compiler API (`createSourceFile` and the
syntactic diagnostics of a program with no lib and no module resolution).
It never builds, imports or runs the checked code.

## Install

```sh
cd ts
npm ci          # toulmin is taken from ../../toulmin/ts (a local path dependency)
npm run build   # tsc → dist/
npm link        # optional: puts the `tango` command on PATH
```

It was tested with Node.js 22. toulmin/ts must be built (`dist/`) because
`parseUsage` is taken from it.

## Generate TypeScript

```sh
tango gen rules.tango.md -t ts -o generated/rules.ts
tango gen ./documents -o ./generated
```

The generator runs entirely in TypeScript. A single file defaults to stdout. Directory input requires an output directory and processes the immediate `*.tango.md` files, parsing them all before writing one module per document. Install `toulmin` and the modules named in See. Each host module must export `Funcs`.

Documents in one directory must name the same package and use distinct subject, rule, case and endpoint names. A document can refer to another document's rules and cases, including in conditions and timer termination checks. References to a rule resolve its imports and definitions in the declaring document. Generate the whole directory to resolve sibling names. Case `is required` fields are descriptive. Endpoint requirements are checked at execution time.

Case evaluation publishes a record under the case name. In input arguments, `judgments["approval"]` reads `ctx["judgments"]["approval"]`. Use `judgments["approval"]["verdict"]` for the claim verdict and `judgments["approval"]["results"]` for the single claim detail. Reading a record does not trigger evaluation. Item-local records stay in their iteration scope. The `judgments` key is reserved and cannot be an output path or iteration variable.

- `cases["gate"](ctx, local)` returns `[verdict, evidence]`. All nodes must reach one general claim through attacks. Optional bullets before numbered steps include `- Cycles are allowed.`, `- Alpha is 1.5.` and `- Exponent is 2.`, each at most once. Pass a `Registry` as `local` for unqualified functions.
- `await provides["inspect"](ctx, local)` executes ordered steps. Each iteration has a fresh scope with parent reads. Successful `once` calls persist by outer context and nested position.
- `internal` lists triggers in source order. Wire events in the host. Call `await internal[i].run(ctx, local)` for an event or timer. Timers accept an optional third `AbortSignal`, test the termination case before each tick, and continue after a failed tick. Intervals must be whole milliseconds in 1–2147483647.
- English and Korean support general, counter and except rules, attacks, supersession, local case composition, all/any, nested endpoint loops, events and timers. Cross-package cases, file/structure/typed definitions, grounds, reporting levels, legacy `using` and time-of-day schedules are unsupported. Host lookup and kind checks run when the generated functions execute. The generator does not implement Go's complete document checker or effect summaries.

Before the numbered case steps, use `- Alpha is ctx["tune"]["alpha"].` or `- Exponent is ctx["power"].`. Each property accepts one constant or context reference and defaults to 1 when omitted. To use a prior verdict, map it to a positive finite number in the workflow and store it in context. Each evaluation reads the values once and holds them fixed through all cycles. Missing or invalid referenced values fail evaluation.

## Usage

```sh
tango check custom [PATH]          # PATH defaults to "."
node dist/bin.js check custom [PATH]
```

PATH is a folder. Each folder under it that holds `.ts` files is one
package. Inside a package the checker skips `*.d.ts` and `*.test.ts`, just
as toulmin's `registryCheck` does. It also skips hidden entries and
`node_modules`.

Each diagnostic is printed as one line on stdout. The lines are sorted by
file, line, column, code and message, and a count line comes last:

```
file:line:col: CODE [level]: message
check N, lint M
```

Lines and columns start at 1, and columns count bytes (UTF-8). A file or
folder that cannot be read (TSP-001) has no position and is printed as
`path:0:0`, as in Go. The exit codes are the same as Go's:

| Exit | When |
|---|---|
| 0 | No check diagnostics. Lint-only output still exits 0. |
| 1 | Check diagnostics, or PATH is missing or not a folder. stderr says `PATH: N check diagnostics`, `PATH: not a folder`, or Node's `ENOENT: …` message. |
| 2 | Usage mistake: more than one PATH, an unknown flag, or an unknown command. stderr shows `Error: …` and the usage. |
| 3 | Internal error (a tango bug). |

### std or custom

There is no flag for this. The nearest `package.json` at or above PATH
decides. If its `name` is `tangostd`, the code is **std**. In every other
case, including a missing, unreadable or nameless manifest, the code is
**custom**. Package paths in messages are that name plus the folder below
the `package.json`, such as `tangostd/expression`.

## Rules

Every code comes from `../go/pkg/custom/codes.yaml`, which is the single
source of codes. `tests/codes.test.ts` checks that each code reported here
is a live code there and has the same name.

| Code | Level | What it checks in TypeScript | Target |
|---|---|---|---|
| TSP-001 | check | A folder or `.ts` file cannot be read. The rest is still read. | both |
| TSP-002 | check | A `.ts` file has a syntax error. Every error is reported at its byte column. That file is then left out. | both |
| TSV-006 | check | A top-level name (function with a body, class, enum, variable) is declared twice in one file, or an exported name is declared in two files of one package. Reported at the later one, with the first position. | both |
| TSV-007 | check | `Funcs` cannot be read statically. It must be `export const Funcs: Registry = { ... }` (Registry from `toulmin`). Every key must be a name or a string literal and every value `{ fn: Name, kind: FuncKind.Rule \| FuncKind.Do, usage: "..." }`: no spread, no other fields, a readable `kind`, a string or template literal `usage` (or a `const` bound to one; it may be left out). If `Funcs` itself or a key cannot be read, TSV-010 is not reported for that package. | both |
| TSV-008 | check | A `Funcs` entry is not an exported rule or do function of its own package. This covers: no `fn`; an `fn` that is not a name; a key that is not the function name (also through `import { X as Y }`); a function not declared in this package (it must be in the Funcs file or imported from a sibling file by a relative path); a function that is not exported; generics; the value form (returns `unknown`/`any`); any other signature; and a `kind` that does not match the signature. | both |
| TSV-009 | check | The usage is rejected by toulmin's `parseUsage` (kebab-case names, `"*"` only alone, only the `in`/`out` sections). A rule with `out:` is also reported. | both |
| TSV-010 | check | An exported top-level function with a rule or do signature is not a key of its package's `Funcs` (or the package has no `Funcs`). | both |
| TSV-011 | check | Custom code imports a database, network, process or file library: `fs`, `child_process`, `cluster`, `net`, `tls`, `dgram`, `dns`, `http`, `https`, `http2`, `sqlite` (with or without `node:`, and their subpaths), the database drivers, `axios`, `node-fetch`, `undici`, `@grpc/grpc-js`, `nodemailer`, `redis`, `ioredis`, `@aws-sdk/*`, `aws-sdk`. Every import form counts: `import`, `export … from`, `import x = require()`, dynamic `import()` and `require()` with a literal. | custom |
| TSV-012 | check | tangostd code imports a database driver (the list in tangostd/ts `tests/no-db.test.ts`): `pg`, `pg-pool`, `postgres`, `mysql`, `mysql2`, `sqlite3`, `better-sqlite3`, `node:sqlite`. Importing a package read in the same run that reaches one of them is also reported, with the import chain in the message. Relative imports are resolved to their folder. | std |
| TSV-013 | check | A tangostd `interface.yaml` declares a database contract. It uses the same signs as Go: `query:` ports, `canonical_ddl`/`canonical_queries`, DDL, SQL statements and `postgres`. | std |

A rule is `function f(ctx: Context, specs: Specs): [number, unknown]`.
`[boolean, unknown]` and `[number | boolean, unknown]` are accepted as in
toulmin/ts. A do is `function f(ctx: Context, specs: Specs): void` or
`async function f(…): Promise<void>`. `Context` and `Specs` must come from
`toulmin`, by a named import (any alias) or a namespace import (`t.Context`).
Parameter names are free.

## Differences from Go

- **Codes not reported.**
  - TSP-003, TSP-004 and TSV-002 are the yongol specs layout rules, and yongol only uses Go.
  - TSP-005 (`_`-prefixed names that the go tool ignores) does not apply: TypeScript reads such files normally.
  - TSP-006 (a folder name that is not a Go package name) does not apply: any folder name can be imported in TypeScript.
  - TSV-001 (package clause) and TSV-003 (`package main`) do not apply: TypeScript has neither.
  - TSV-004 and TSV-005 are retired.
- **The codes.yaml examples are Go.** The tests use TypeScript examples for each code under `tests/testdata/`.
- **Packages.** A package is a folder of `.ts` files. Files in one folder share the package's exported names; non-exported names are per file.
- **Registry entries.** As in toulmin/ts, an entry states its `kind`; Go reads the kind from the signature only. A `kind` that does not match the signature is TSV-008.
- **The value form.** toulmin/ts has no value form. A function returning `unknown` or `any` is taken as the counterpart and gets the value-form message.
- **The I/O rule (TSV-011)** is the TypeScript counterpart of Go's import list. The global `fetch` is not detected (it is not an import). No file is exempt: Go exempts `yongl import` generated files, but yongol only generates Go.
- **The std marker** is the `package.json` name. Go uses the `go.mod` module path.

## Tests

```sh
npx vitest run
```

The tests also check `~/6-github/toulminhq/tangostd/ts` and expect no diagnostics.
That test is skipped when the folder is missing.

## License

MIT. See [LICENSE](../LICENSE).
