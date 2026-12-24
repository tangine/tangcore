# tangdown — Manual for AI Agents

tangdown is TANGEUL, a markdown policy language compiled onto the tangine rule engine (`github.com/tangine/tangine/go/pkg/tangine`, imported as a dependency; see `go.mod` for the version). For engine concepts (Graph, Rule, Spec, Ground, verdict computation, evaluation flow), see the tangine Go MANUAL: https://github.com/tangine/tangine/blob/main/go/MANUAL.md

Module `github.com/tangine/tangcore/go`. See the [build instructions](README.md#install) for the generated CLI.

> [!IMPORTANT]
> **Start with the question the application must answer.** For example, “Does this file violate any rule?” can be a parent case. Give each independent reason its own child case and express rebuttals and exceptions where they apply.
>
> Before adding a loop, a callback, or new syntax, check whether composing existing cases answers the question. Use `for each` when the workflow needs to act on each item.

## Design a judgment from the top down

Suppose a file validator already defines `F1`, `F2` and `Q1`. The following fragment of `tangdown:Cases` answers “Does this file fail any of these checks?”

```md
- in case of `file validation failed`
  1. `too many functions` is a general rule checking `F1`
  2. `too many types` is a general rule checking `F2`
  3. `excessive nesting` is a general rule checking `Q1`
```

Each reason can establish failure on its own. Requiring all three would miss a file that violates only `F1`. Measure the file once in the workflow and make the facts available to the child cases. Reuse existing rule functions for the individual questions.

**Check what the caller needs to know.** A workflow can use the parent verdict to decide whether to report a failure. A diagnostic tool also needs to identify every violation. Test a file that violates two rules at once and verify that both findings and their evidence survive. Check separately that an evaluation error does not hide later findings. A positive parent verdict alone cannot establish either property.

## Packages

| Package | Description | README |
|---|---|---|
| `pkg/tangdown` | Runtime used by generated code: saga compensation, once guards | see "Key API by Package" below |
| `pkg/ast`, `pkg/parser`, `pkg/validate`, `pkg/effects`, `pkg/eval`, `pkg/gen`, `pkg/materialize`, `pkg/types` | AST, markdown parser, validator/lint, effect summary, reference evaluator, Go codegen, list materialization, field types | see "Key API by Package" below |
| `pkg/codec/en`, `pkg/codec/ko`, `pkg/codec/scan` | EN/KO surface codecs over a shared locale-blind span scanner | `TANGEUL.en.md`, `TANGEUL.ko.md` |
| `pkg/tangeul` | TANGEUL binary stream: the `.geul` SSOT the CLI operates on (load/save, AST+prose tiling) | `pkg/tangeul/README.md` |
| `pkg/custom` | Go host functions against the function contract (`tangdown check custom`), with tangstd `diagnostic.Diagnostic` diagnostics and its own `codes.yaml` | `pkg/custom/README.md` |
| `pkg/check` | Host functions used by the generated CLI | `test/README.md` |

## How to Navigate

1. Read `codebook.yaml` — project vocabulary
2. Full read only the files you need, then work (the repo follows filefunc: one function per file)

---

## TANGEUL — Markdown Policy Language

TANGEUL compiles a markdown document straight into a `tangine` defeats
graph plus ordered endpoint execution. The old prototype parser/validate has been fully
replaced by the pipeline below (the root package `tangdown` is the runtime;
parsing/validation/codegen live in dedicated subpackages). The grammar
reference is [TANGEUL.ko.md](../TANGEUL.ko.md), the canonical edition; its
English translation [TANGEUL.en.md](../TANGEUL.en.md) covers the same grammar —
the `do`/`once`/`when`/`unless`/`is`/`a`/`rule`/`don't` keyword surface (`undo`,
`run` and `check` are recognized and rejected), step timing, and effect
summaries — and the two editions differ only in language: one fault is one
diagnostic code in either ([DIAGNOSTICS.ko.md](../DIAGNOSTICS.ko.md)).

Judgment has three layers: an atomic judgment is a rule function (Go —
your host function or the comparisons of tangstd's `expression` package
(`` see `expression` from `tangstd/expression` ``) such as `IsAtLeast`,
`IsIn`, `IsNotEmpty`, declared through See and a `tangdown:Rules` host rule with `{…}` arguments); combining judgments
(warrants, rebuttals, exceptions, `checking` another case) is a case; the
conclusion is the tangine evaluation. Use `all` or `any` to judge a case for each list item.
An empty list gives +1 for `all` and −1 for `any`. In Provides, use
`for each` to run a numbered block in list order.

### Document Shape (8 sections, in order)

| Section | Purpose |
|---|---|
| `tangdown:Subject` | names the package and the document (`this document is \`name\` of \`package\``) |
| `tangdown:See` | imports (`see \`alias\` from \`pkg/path\``); a TANGDOWN package directory relative to the document, or a Go package's language-neutral logical path (`tangdown/<pkg>`, `tangstd/<pkg>`, else relative to the project root) — public generated packages accept full Go import paths. Built-in and internal packages require logical paths (TGP-026) |
| `tangdown:Definitions` | constants, struct types, inline JSON string-list Backing, and registry-loaded file Backing |
| `tangdown:Rules` | named host rules (`` `n` uses `alias`.`F` ``, KO `` `n` 은 … `별칭`.`F` 쓰는 규칙이다 ``); owns `with` criteria and `{…}` arguments and `grounded on` fact contracts. The condition-rule (expression) grammar is removed (TGP-020) |
| `tangdown:Cases` | binds named Rules to general/counter/except graph roles and case-specific qualifier/level; also owns supports, attacks, supersedes, and checking. Cases only judge — a `do`/`undo`/`run` edge in a case is an error |
| `tangdown:Systems` | named systems that judge several cases per tick, up to a tick limit. Each tick runs Observe → Judge → Act → Stop (Observe and Act are optional). Judged cases all read the previous tick's verdicts, never each other's new ones; stop cases read the new verdicts. A Provides body runs one with `` execute system `S` ``. Go generation only, no `.geul` encoding (TANGEUL.en.md §System phases) |
| `tangdown:Provides` | external entry points (endpoints); the numbered body runs in order and supports required inputs, `for each` blocks and conditional or unconditional `do` statements; `run`/`check` there is an error |
| `tangdown:Internal` | event/tick-driven triggers with no external caller; the numbered body holds only `do` statements, run in order; `run`/`check` there is an error |

Only `tangdown:Subject` is required. `tangdown:Cases`, `tangdown:Provides` and `tangdown:Internal` are each optional, but a document needs at least one of them (TGP-005), and a `tangdown:Cases` section, when present, needs at least one case. A document without cases (an operation document with only Provides and/or Internal) conditions its `do` statements on cases of other documents of the same package; a case of another TANGDOWN package is a `do` condition as `` `alias`.`case` `` (the alias declared in See, TGV-010; a TANGDOWN-package alias, TGV-028; the case present there, TGV-009), and `gen` calls that package's `alias.Checking<Case>`.

### Judgment and Execution

Cases only judge. A `Provides` endpoint body is a numbered list (`1. `, `2. `, …)
that runs top to bottom and holds only required inputs and `do` statements; an
Internal body holds only `do` statements and runs the same way. `run`/`check`
are removed (an error in both). A `do` statement's condition is a case (not a
node) of the same document — `` do `F` when `C` `` fires if case `C`'s verdict is
`> 0`, `` do `F` unless `C` `` fires if it is `≤ 0` (rejection = negated
condition + `do`), and `` do `F` `` without a condition always fires (KO
`` `F` 한다 ``; a certainty gate or `unless` needs a condition). Naming a case in
a condition is the judgment: a case is judged once per endpoint/Internal
execution, when it first appears in a condition, and its verdict and evidence
are reused until the execution ends, even if later `do`s change ctx. Likewise
the same rule function with the same Backing is evaluated once per execution,
even when several cases use it; generated code remembers the result.
`is required` is checked at its written position. A `do` that returns an error
stops the execution, which returns that error. `once` guards a `do` (`tangdown.OnceDone` / `tangdown.OnceMark`)
so a retried call with the same ctx does not repeat the action. `undo` is no
longer accepted in a case, an endpoint or an Internal body, so the runtime's saga compensation
helpers (`tangdown.PushCompensation`, `tangdown.Compensate`,
`tangdown.CommitCompensation`, `tangdown.Review`) have no source form for now —
compensation is decision pending. In generated Go one case is one rule func
`func(tangine.Context, tangine.Backing) (float64, any)` exported as
`Checking<Case>` (the verdict of the case's single claim and that claim rule's
evidence), and one endpoint is one do func
`func(tangine.Context, tangine.Backing) error`; the `once` key is
`once:<subject>.<endpoint>#<n>`. A See alias may be a Go keyword or predeclared
identifier (`error`): `gen` imports it as `<alias>pkg` (`errorpkg`). Host
functions such as `error`.`Response` are the application's; tangdown does not
create them.

### Host function signatures

| Use | Go signature |
|---|---|
| rule (`uses`) | `func(tangine.Context, tangine.Backing) (float64, any)` — verdict in `[−1, 1]`, positive means the rule holds (the old `(bool, any)` is deprecated, removed in the next cleanup) |
| `do` action | `func(ctx tangine.Context, backing tangine.Backing) error` — values through ctx, criteria and addresses through Backing |

An endpoint's `do` statements are carried in `ast.Endpoint.Execs []ast.Exec`,
an Internal trigger's in `ast.Internal.Execs` (source order; `Exec.Node` =
condition case, empty for an unconditional `do`; `Exec.NodeAlias` = the See alias when the condition is `` `alias`.`case` `` of another TANGDOWN package, judged by that package's `alias.Checking<Case>`; `Exec.Unless` = negated condition).
A `do` may carry named arguments (JSON plus unquoted keys and ctx references) and a json-like output block — EN
`` do `math`.`Sum` once with {list: ctx["list"], key: "money"} into {total: ctx["total"]} when `C` ``,
KO `` `C` 면 한 번만 {list: 맥락["list"], key: "money"} 로 `math`.`Sum` 해서 {total: 맥락["total"]} 에 쓴다 `` —
carried as `ast.Exec.Args []ast.DoArg` / `ast.Exec.Outputs []ast.DoOutput`. A ctx
reference may go two levels deep (`ctx["user"]["id"]`, `Sub`), never three. An
argument value may also be a nested object or array (`DoArg` Kind
`object`/`array`, `Items`): level 2 is an object or an array, level 3 only an
object inside a level-2 array, with scalar values; a scalar is a ctx reference
or any JSON literal — string (standard escapes), number, `true`/`false`, `null`
(`` do `auth`.`IssueToken` with {claims: {id: ctx["user"]["id"], sid: ctx["user-sessions"]["id"]}} ``).
The output block has one or more `name: ctx[…]` entries
(`` into {token: ctx["mt"], hash: ctx["mt-hash"]} ``, KO `해서 {…} 에 쓴다`); the
old `into ctx["k"] as name` / `해서 맥락["k"] 에 name 을 쓴다` forms are errors.
Such a `do` round-trips between EN and KO. `gen` passes them as `tangine.Backing`
of `tangine.InSpec` (ctx `Path`; string, `int64` for an integer, `float64` for any other number,
`bool`, `nil` for `null`, or a `map[string]any`/`[]any`
built at call time whose ctx references are read when the `do` runs, `nil` if
missing) and one `tangine.OutSpec` per output entry. A host rule takes arguments
the same way through its `with` clause
(`` `n` uses `auth`.`VerifyPassword` with {password: ctx["request"]["password"]} ``,
KO `` … {…} 을 기준으로 하는 … 쓰는 규칙이다 ``), generated as `.With(tangine.InSpec{…}, …)`.
`gen`/`check` match aliased calls against the package's `Funcs` (kind, Usage
`in:`/`out:` names); a Usage whose `in:` is the lone wildcard `"*": T` (e.g.
tangstd `response`.`JSON`) takes any argument names, so only kind and outputs are checked.
`encode` has no `.geul` slot for endpoint
or Internal `do` statements, so it rejects them with an explicit error.

### Effect Summary

Per the spec, an endpoint's effect summary is its own `do` statements, in
source order — an audit trail of "what can this endpoint actually do" without
executing anything. Cases contribute nothing (a case named in a condition,
and `checking`, only judge). `tangdown effects` lists the `do` statements of
Provides and Internal bodies.

### Key API by Package

| Package | Role | Key API |
|---|---|---|
| `pkg/tangdown` | runtime used by generated code: saga compensation + once guards | `Required(ctx, fields...) error`, `ErrRequired`, `InitCompensation(ctx)`, `PushCompensation(ctx, fn)`, `Compensate(ctx) error`, `CommitCompensation(ctx)`, `OnceDone(ctx, key) bool`, `OnceMark(ctx, key)`, `Review(ctx, cause, comp) error`, `ReviewError{Cause, Compensate}` |
| `ast` | locale-independent AST types | `Document`, `Case`, `Node`, `InlineRule`, `Exec`, `Endpoint`, `Definition`, `Ref`, `Role`, `Span`. Source positions, filled alike by the English and Korean parsers, in 1-based **byte** columns with exclusive ends: every statement has `Line`, `Col`, `EndLine`, `EndCol` (the statement text after indentation and list marker, on its one line); `Document.SubjectSpan` is the subject statement; sub-elements carry an `ast.Span` covering the token as written — `Ref.Span`, `NameSpan` (definition, field, rule, case, node, endpoint), `See.AliasSpan`/`PackageSpan`, `Require.FieldSpan`, `Attack.TargetSpan`/`AttackerSpan`, `Supersede.SupersederSpan`/`SupersededSpan`, `Exec.CondSpan`, `DoArg.NameSpan`/`ValueSpan` (nested items too), `DoOutput.NameSpan`/`KeySpan`, `Document.PackageSpan`/`SubjectNameSpan`. Not located: `with`/`grounded on` term lists, internal event/interval/`until`, certainty gates, field types, definition values. A `.geul` stream carries no positions (zero) |
| `parser` | English markdown → AST | `Parse(path string) (*ast.Document, error)`, `ParseSource(src, path string) (*ast.Document, error)` — a parse error is a `diag.List` of TGP diagnostics with statement spans |
| `tangeul` | binary SSOT stream: `.geul` load/save + AST/prose tiling | `Load`, `Save`, `EqualIgnoringLine`; en/ko surface codecs implement `doc.Codec` (see `TANGEUL.en.md`, `TANGEUL.ko.md`) |
| `validate` | structural checks + advisories, as coded diagnostics (`DIAGNOSTICS.ko.md`) | `Diagnose(doc *ast.Document) diag.List` (every TGV error, then every TGL warning, in one list), `Validate(doc *ast.Document) error` (the TGV errors as a `diag.List`, nil when none: malformed/duplicate names, See aliases that are not Go identifiers, dangling references, definition/rule/node binding conflicts, invalid `every` intervals, with terms, do/rule argument and output blocks, weights/forces outside `[0, 1]`, Go identifiers gen cannot emit, checking/don't/supersede cycles — and execution statements in a case, which only a `.geul` stream or a hand-built AST can still carry), `ValidateReferences(doc *ast.Document) error` (only the dangling-reference rules, in line order; `tangdown encode` runs it on the parsed `.md` so every reference error carries its `.md` line), `Lint(doc *ast.Document) []string` (the TGL warnings as text: a `do` without `once` in a `tangdown:Internal` body, certainty gates outside `(50%, 100%]`, time-of-day `every` schedules, which `gen` does not support) |
| `diag` | the TG codes and the diagnostic list shared by the parsers and the validator; one diagnostic is tangstd `diagnostic.Diagnostic` (`LevelCheck` = error, `LevelLint` = warning) | `List` (`[]diagnostic.Diagnostic`; implements `error`; text is one `path:line: message` per diagnostic), `FromError(err) (List, bool)`, `List.Locate(src)` (fill the statement span), code constants `Code*` (TGP parse, TGV validate, TGL lint — listed in `DIAGNOSTICS.ko.md`) |
| `effects` | static effect-summary analyzer | `Closure(doc *ast.Document, endpoint string) ([]Entry, error)`, `List(doc *ast.Document) []Entry`; `Entry{Owner, Func, Once, Case, Unless, Certainty}` |
| `gen` | AST → Go source | `Generate`, `GenerateWithOptions`, `GeneratePackage(docs []*ast.Document, opts []GenerateOptions) (files []string, helpers string, err error)` (the documents of one package: one Go file per document plus one shared helper file) (`GenerateOptions.Imports` maps a TANGDOWN-package See alias to its generated Go import path; `tangdown gen` fills it from `registry.TangdownImports`) — definitions and materialized list Backing, rules, case graphs, endpoints, internal triggers, `gofmt`-ed. A host function reached through a See alias is emitted with an upper-case first letter (`` `bank`.`withdraw` `` → `bank.Withdraw`); a See path is a language-neutral logical path (TANGEUL §Logical paths) resolved to a Go import path: `` see `x` from `tangdown/<pkg>` `` imports `github.com/tangine/tangcore/go/pkg/<pkg>`, `tangstd/<pkg>` imports `github.com/tangine/<standard-module>/go/pkg/<pkg>`, any other path goes under the module of the document's nearest `go.mod` (`internal/pay` → `<module>/internal/pay`) |
| `tangeul/registry` | TANGDOWN packages: See path kind (a directory of TANGDOWN documents relative to the document, else a Go package's logical path), package loading and the package check | `CheckPackage(dir string) (docs []*ast.Document, diags diag.List)`, `DiagnosePackage(dir string) diag.List` (per document the TGV/TGL of `validate.DiagnoseInPackage`, then the package rules TGV-027…032, TGL-005), `TangdownImports(doc *ast.Document) (map[string]string, error)`, `ReadDocument(path string) (*ast.Document, diag.List)` (one `.md`/`.geul` document, or its TGP / TGV-032 diagnostics), `PackageDirs(root string) []string` (every directory under root, root included, holding TANGDOWN documents — `tangdown check md <dir>`) |
| `translatego` | single entry point of the direct translation path `.md → .go` (not via `.geul`; the long-term canonical path is `.md → .geul → .go`) | `Translate(dirs []string, opts Options) (files []File, diags diag.List, err error)` — per package directory `registry.CheckPackage`, then `gen.CheckFuncs` and `gen.GeneratePackage` with `registry.TangdownImports`; files `<doc>.go` beside each document plus `tangdown_helpers.go` per package, returned not written |
| `materialize` | eagerly snapshots file-backed Definitions | `DefinitionLoaderRegistry`, `DefinitionLoadRequest`, `DefinitionSnapshot`, `Lists` |
| `types` | base field types for `Definitions` | `Valid(typeName string, v any) bool` — text/number/integer/boolean/date/time/currency/quantity/email/url |

### Syntax-directed list Definitions

An inline JSON string array is a built-in list Spec, not a plain constant:

```markdown
- `blocked domains` means ["spam.example", "mail.example"]
```

Only JSON `[]string` is accepted. An entry whose first non-space character is `[` is reserved for this form; malformed, numeric, mixed, nested, or trailing JSON is a load error rather than a silent constant downgrade.

A file-backed list names a consumer registry loader and a string path:

```markdown
- `blocked domains` reads `JSON list` from "./blocked.json"
```

`CompileDocument` and `GenerateWithOptions` eagerly resolve every file Definition once. The `tangdown gen` CLI passes a registry with one loader, `JSON list` (the file holds one JSON array of strings), so this example works from the CLI. Relative paths are resolved against `Document.Path`; missing registry entries and loader/file/parse failures abort compilation or generation. The loader returns a portable string-list snapshot, so eval and generated Go use identical data. Generated code embeds the snapshot and performs no file IO or init-time panic.

### Rule declarations, Case bindings, and priority chains

New documents declare predicate properties in Rules:

```markdown
## tangdown:Rules
- `blocked` uses `policy`.`IsBlocked` with `blocked domains` grounded on `request`

## tangdown:Cases
- in case of `access`
  1. `blocked` is a counter rule, level fail
```

Legacy Case-local `using`/`with`/`grounded on` remains readable only when no same-name Rules declaration exists. Repeating those properties in a same-name Case binding is an error.

`` supersede in order: `A` > `B` > `C` `` is the compact form of `A→B`, `A→C`, and `B→C`. A chain requires at least three distinct registered names. Source declarations remain available for codec roundtrip; graph generation emits each same-direction pair once, while cycles remain errors.

### TANGEUL — the binary stream the CLI operates on

`tangdown ast`, `effects` and `decode` read **`.geul` only** and do not parse
`.md`. `tangdown encode <file.md>` absorbs an authored markdown surface
into a `.geul` file (the `tangeul` package — AST + verbatim prose
spans, locale-independent, the single source of truth; the file is exactly one
GEUL t002 DOC whose records follow the TOULMIN codec, see
`pkg/tangeul/README.md` §Binary format), and `ast`/`effects` load that
`.geul`. The long-term path stays `.md → .geul`; `check md` and `gen` take a
`.geul`, a `.md` or a directory, so a document is checked where it is
authored, and `translate` takes a `.md` or a directory (§Commands). The authoring
locale (en or ko) is auto-detected from the first `## tangdown:` section header's
keyword (English `Subject`/`Cases`/… vs Korean `주제`/`사안`/…) and resolved to
the matching registered `doc.Codec`; the whole document is one locale. `tangdown
decode` renders a stream back to text — byte-identically (mode 1) or
regenerated into a target locale (mode 2, `--locale en|ko`), so an EN-authored
`.geul` can be rendered as a Korean audit surface and vice versa. Because the
stream does not store authored line numbers, `check` diagnostics of a `.geul`
normalize their `path:line:col` prefix to `<file>.geul:0:0` (`check` on the
`.md` gives the authored line and column). Errors caught during
`encode` carry the original `.md` line, and `encode` writes no `.geul` when it
finds any: a section-structure error (section order, a duplicate or malformed
`## tangdown:` header) stops at once, while statement errors and undefined
references (nodes, cases, aliases — `validate.ValidateReferences`) are all
collected and reported in one run.

### Example

```
$ tangdown encode pkg/parser/testdata/transfer.md -o transfer.geul

$ tangdown check md transfer.geul
ok

$ tangdown effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)

```

This example and the `gen` output below were produced under the previous
case-attached model (`do`/`undo`/`run` inside cases) and are out of date. Under
the current spec the `do` statements live in the endpoint and Internal bodies,
`undo` is not accepted (decision pending), the effect summary is the endpoint's
own `do` statements, and `tangdown gen` emits one do func per endpoint (arguments
and outputs become `tangine.InSpec`/`OutSpec` Backing). The updated outputs are pending.

The fixture keeps `` see `log` from `tangdown/log` ``, which `gen` would import as
`github.com/tangine/tangcore/go/pkg/log` — a package this module does not ship. A
real document points `log` at its own package:

```
$ sed 's#`tangdown/log`#`app/log`#' pkg/parser/testdata/transfer.md > transfer.md
$ tangdown encode transfer.md -o transfer.geul
$ tangdown gen transfer.geul --target go | head -10
// Code generated by tangdown. DO NOT EDIT.

package transfer

import (
	log "app/log"
	bank "bank/core"
	tangdown "github.com/tangine/tangcore/go/pkg/tangdown"
	tangine "github.com/tangine/tangine/go/pkg/tangine"
)

$ tangdown gen transfer.geul --target go | grep -n 'bank\.Withdraw'
46:			if err := bank.Withdraw(t.Ctx(), nil); err != nil {
```

---

## Commands

```bash
tangdown encode <file.md> [-o out.geul]       # absorb a .md surface into a .geul stream (locale auto-detected)
tangdown translate <file.md|dir> --to ko|en [-o out]  # translate TANGDOWN syntax between Korean and English (dir: -o required)
tangdown decode <file.geul> [--locale en|ko] [-o out]  # render a stream back to text (default: mode-1 byte-identical; --locale: mode-2)
tangdown check md <file.md|file.geul>         # check one document: validate + lint + Funcs; prints "ok" or diagnostics
tangdown check md <dir>                       # package-check every TANGDOWN package under <dir>, recursively (<dir>/.tgignore applied)
tangdown check custom [PATH]                  # check the Go host functions (rule, do) under PATH (default ".") against the function contract
tangdown ast <file.geul>                       # load and print the AST as indented JSON
tangdown effects <file.geul> <endpoint>        # print the static effect summary of <endpoint>
tangdown effects <subject>.<endpoint> --dir DIR  # same, resolving <subject> by scanning DIR for a matching .geul (default DIR ".")
tangdown gen <dir|file.md> --target go -o <folder>  # check like `tangdown check md`, then generate each package into <folder>
tangdown gen <file.geul> --target go [-o <folder>]  # check, then generate one document (stdout, or <folder>/<name>.go)
```

`tangdown check` is a command group with no path of its own: its
subcommands are `md` (TANGDOWN documents) and `custom` (Go host functions). Bare `tangdown check` prints its help;
any other argument — the old `tangdown check <path>` form included — is an
unknown command (usage error, exit `2`).

`tangdown check custom [PATH]` runs `custom.ParseDir` on PATH (default `.`, a
folder) and prints `diagnostic.Sort`ed diagnostics, one `String()` line each on
stdout, `file:line:col: CODE [level]: message`, then `check N, lint M`; with a
check diagnostic the exit status is `1`. Only `go/parser`, `go/ast` and
`go/token` are used. PATH is one Go package or a tree of them; a yongol specs
folder (holding `manifest.yaml`) stands for its `internal/` and gets the specs
layout rules (TSP-003, TSP-004, TSV-002). The module of the nearest `go.mod`
decides the target, with no flag: the tangstd module
(`github.com/tangine/tangstd/go` or a module below it) may not touch a
database — TSV-012 for a DB import, direct or through its own packages (the
chain is in the message), TSV-013 for an `interface.yaml` declaring a DB
contract — and any other code is custom and may not do I/O (TSV-011). The
diagnostics are tangstd `diagnostic.Diagnostic` (byte columns, level
check/lint), with codes `TS[PVL]-NNN`; the
codes are in `pkg/custom/codes.yaml` (`custom.CodeInfos`), described in
`pkg/custom/README.md`, `RULES.md` and `GRAMMAR.md`.

`tangdown gen <path>` checks `<path>` exactly as `tangdown check md <path>` does — a
directory every package under it (the same directory walk), a `.md` the
package of its directory (`registry.CheckPackage`), a `.geul` that document
alone — and the Funcs check after it. With any error diagnostic nothing is
generated: the lines `tangdown check md` would print go to stderr and the exit
status is `1`; warnings go to stderr and generation goes on. `--target`/`-t` is
required, with no default; `go` is the only target, and a missing or unknown
value is a usage error (exit `2`).

A directory or a `.md` is generated by `translatego.Translate`, package by package,
into `-o` (required): a package directory at `<input>/a/b` is written to
`<folder>/a/b` (for a `.md`, its package goes straight into `<folder>`), one
`<document>.go` per document (the document file name with `.go`) plus the
package helper file `tangdown_helpers.go`. Only those files are written: one of
the same name is overwritten, other files under `<folder>` are kept and nothing
is deleted. The generated code imports another TANGDOWN package at the Go import
path of that package's document directory (`registry.TangdownImports`) and calls
its own package's host functions unqualified, so the output builds where the
documents are — `-o` set to the input directory (`tangdown gen services -t go -o
services`) writes the files beside the documents and their host `.go` files.

A `.geul` is the former single-document path (`gen.GenerateWithOptions`, the
helpers inline in the one file): without `-o` the source goes to stdout as
before; `-o` is now a folder and the file is `<folder>/<name>.go`. The old
`-o out.go` file-path form is refused with an error naming the new place
rather than taken as a folder called `out.go`.

`tangdown check md <path>` on a file checks only that file, as a package of one
document (the single-document rules: `validate.Diagnose`): a `.md` is parsed in
the language (Korean or English) of its `## tangdown:` section headers, a `.geul`
is read with its tiling verified (`registry.ReadDocument`); any other extension
is an error. On a directory it walks everything under it (`registry.PackageDirs`,
symbolic links not followed): every directory holding TANGDOWN documents (a `.md`
with a `## tangdown:` section header, or a `.geul`; a `.geul` beside its `.md`
source is read once) is one TANGDOWN package and gets the package check
(`registry.CheckPackage`: the per-document rules run knowing the package, plus
the package rules TGV-025/027…032 and TGL-005). Directories without TANGDOWN
documents and non-TANGDOWN files are skipped. A document (single file) or package
(directory) without errors then gets the Funcs check (`gen.CheckFuncs`), whose
errors are diagnostics TGV-033…037 and TGV-040 (a referenced Go package — the
See logical path resolved by the Go rule — whose Funcs cannot be read: not located, not parsed, or not a literal) printed like
the others.

The directory walk of `tangdown check md <dir>` and `tangdown gen <dir>` is one
function (`walkPackages` in `pkg/check`) and reads `<dir>/.tgignore` —
that file only, no parent directory's; without it nothing is left out, and
there are no default exclusions (`defaultIgnorePatterns`, empty, is the one
place that would add them). The syntax and matching are gitignore's, by
tangast's `ignore` package (`go/pkg/ignore`; the walk is checked against
`git ls-files --ignored` by `TestGitParity`): `#` comments, `!` re-includes
with the last matching pattern winning, a trailing `/` matches directories
only, a leading or inner `/` anchors to `<dir>`, `*`/`?`/`[...]` stay within
one path component, `**` spans components, and an ignored directory is not
entered, so nothing below it can be re-included. A package directory that it
or one of its parents is ignored is not checked and not generated. A See of a
checked document that resolves to such a package is TGV-039 (its generated
code would import a package `tangdown gen <dir>` does not write). A file given
directly is processed regardless. Patterns decide directories: one naming a
single document file does not remove that document from its package.

Every `check` diagnostic, error or warning, is one line on stderr:

```
path:line:col: CODE severity: message
orders/b.md:7:3: TGV-030 error: case "paid" is also declared by orders/a.md of the same package
billing/pay.md:0:0: TGL-005 warning: package "pay" differs from its directory name "billing"
```

`CODE` is `TGP-NNN`, `TGV-NNN` or `TGL-NNN` (`DIAGNOSTICS.ko.md`); severity is
`error` or `warning`; line and column are 1-based, `0` when unknown. The column
counts **bytes** from the start of the line (as `diagnostic.Pos` and go/token do — a
Hangul syllable is 3 bytes). A diagnostic about a `.md` points at the part of the
statement it is about (a name, reference, argument key or value, output, See
path — the AST positions both parsers fill), else at the statement; one that
carries only a line gets the statement start from the source
(`diag.List.Locate`). It is
a line of `diag.List.Error()` (`path:line: message`) with the column, code and
severity added (`LevelCheck` prints as `error`, `LevelLint` as `warning`). Lines are sorted by path, then line, then column; an identical
repeated line is printed once. Warnings share stderr with errors so
the report is one sorted stream; stdout carries only `ok`, printed when there
is no error (exit `0`, warnings alone succeed). Any error exits `1`.

Each error is printed once, to stderr; the usage text is shown only for a
usage error. Exit status: `0` success (warnings only), `1` document validation
or parse error, or I/O error, `2` usage error (wrong argument count, unknown
command or flag), `3` internal error. `encode` writes the `.geul` with mode
`0644`; an `-o`/`--out` path that is a directory is an error.
