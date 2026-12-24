# TANGEUL

**Toulmin Argument Nute Graph - General Encoding Unified Language — English translation (canonical: `TANGEUL.ko.md`)**

An executable language written by AI and read by humans. A markdown file is the executable code itself.

Core principle: **repetition is only safe on top of idempotency, and failure is never silent — a failing step stops the endpoint and returns its error.** In this language's domain of use (autonomous RPA handling money, e.g. tax/banking), re-firing every tick becomes a double transfer, and a half-executed process is the most dangerous state. TANGEUL blocks the first at the language level (`once`); how a half-executed endpoint is compensated is **decision pending** (§undo).

**Cases only judge; endpoints execute in order.** A case (`tangdown:Cases`) holds judgment only. Execution — `do` statements — lives in the body of a `tangdown:Provides` endpoint or a `tangdown:Internal` trigger, which runs top to bottom; a `do` is conditioned on a case of the same package — or `` `alias`.`case` `` of a See-declared TANGDOWN package — being established (`when`) or not (`unless`), or has no condition and always fires.

**This is the English translation.** The canonical edition of TANGEUL — semantics and surface alike — is the Korean edition (`TANGEUL.ko.md`); this document follows it and defines the English surface (keywords and word order) of the same language. Grammar work changes the Korean edition first, and this edition is brought in line with it; where the two differ, the Korean edition wins. Every English sentence corresponds one-to-one to a Korean one and parses to the same AST, with the same Go generation.

## File format

Markdown (`.md`). List items inside `## tangdown:` sections are executable code; text outside those sections is documentation.

- `## tangdown:SectionName` — start of an executable code section. The header is exactly `## tangdown:` plus a section name: `##tangdown:`, `### tangdown:`, `# tangdown:`, `## Tangdown:`, `##  tangdown:` (two spaces) and an empty name are a "malformed tangdown section header" error, and an unknown name is an "unknown tangdown section" error. A section ends at the next ATX heading (`#` to `######` followed by a space or the end of the line). A leading UTF-8 BOM is ignored.
- **One locale per document.** The first `## tangdown:` header fixes the document's locale (`Subject`/`Cases`/… for English, `주제`/`사안`/… for Korean) and the whole document is read with that codec; a header of the other locale afterwards is an "unknown tangdown section" error. A `.geul` stream is locale-free, so `tangdown decode --locale en|ko` renders it in either locale.
- `- statement` — unordered executable code: top-level items of every section (including the `in case of`, `provides` and `on`/`every` heads themselves) and the nested items of a struct Definition
- `1. statement` — ordered executable code. Numbers start at 1 and run without gaps; a non-contiguous number is a parser error
- Use bullets for optional case properties before the numbered body. Number case rules and edges, endpoint steps and internal steps consecutively from 1.
- `  - ` / `  1. ` — nested list. Only statements that open a block take nested items (`in case of`, `provides`, `on`/`every`, a struct `means`, or a Provides `for each`). A nested item under any other statement — the Subject, a See, a constant Definition, a node, a `do` statement, a Rules entry — is an error
- `- ~~statement~~` — strikethrough is a comment. Ignored by the parser. An edge referencing a struck-through node without strikethrough is an error
- **Inside a `## tangdown:` section only blank lines and `- ` / `N. ` list items are allowed.** Any other non-blank line is a `file.md:N: unreadable line in tangdown section` error: another list marker (`* `, `+ `, `1) `), a `-` not followed by a space (`-x`, `-<TAB>`), a line with no list marker (prose), a `#…` line that is not a heading, or a fenced code block (```` ``` ````/`~~~`). An item indented less than its first sibling is also an error. Prose belongs outside the sections
- `## General Heading` / other text outside `## tangdown:` sections — documentation (ignored by the parser). Headers and list items inside a fenced code block there are not parsed

## Naming rules

All user-defined names **must be backtick-quoted**. Only keywords (`is`, `a`, `rule`, `don't`, `do`, `once`, `when`, `unless`, etc.) are used without backticks.

Double quotes and backticks have one uniform meaning in every syntactic position: a matching outer pair of double quotes denotes a string value and is syntax (the quotes are not part of the value), while backticks always denote a name, variable, or path component. This applies equally to definition values and the values of `{…}` argument blocks. Unquoted literals retain their existing meaning.

```
`authenticate` is a general rule
don't `authenticate` when `block ip`
do `arm`.`placeCup` once when `can place cup`
do `error`.`Response` with {code: 403, message: "exam_close"} unless `can take exam`
```

Backticks visually separate variables from keywords. Backticked = user-defined name; un-backticked = keyword or literal.

A backtick name must be non-empty, with no leading or trailing whitespace, no run of consecutive spaces, and no control characters or invalid UTF-8 (a parser error). A name must also survive Go code generation: `tangdown check md` (`validate.Validate`) rejects a name whose generated Go identifier collides with another name's in the same scope (`order received` and `orderReceived`, or two Korean names that transliterate alike — a Hangul name becomes its Revised Romanization spelled per syllable, without sound changes: `출금 가능` → `ChulgeumGaneung`; runtime string keys such as `once:…` keep the original Hangul), with a Go keyword, with a name the generated code reserves (`g`, `tangdown`, `tangine`, …) or with an import name, and a name that leaves no identifier at all (only Han characters or emoji). The message shows both original names and the identifier. A See alias itself may be a Go keyword or a Go predeclared identifier (`error`, `string`, `len`, …): `tangdown gen` imports such a package under the name `<alias>pkg` (`error` → `errorpkg`), and the collision check uses that import name.

## The seven sections

| Section | Role | Required | Allowed syntax |
|---|---|---|---|
| `tangdown:Subject` | Subject declaration (package and document name) | required | `this document is … of` |
| `tangdown:See` | Reference declaration | optional | `see ... from` |
| `tangdown:Definitions` | Term and Spec definitions | optional | `means ... as`, JSON string arrays, `reads ... from`, `has ... as` |
| `tangdown:Rules` | Predicate declarations | optional | `` `name` uses ``, `with`, `grounded on` |
| `tangdown:Cases` | Judgment | optional | `in case of`, `is required`, `is a .../counter/except rule`, `checking`, `qualified`, `don't ... when`, `attacks ... with force`, `supports`, `supports ... with force`, `supersedes`, `supersede in order:` |
| `tangdown:Systems` | Several cases judged tick by tick | optional | `System ... runs for at most N ticks`, `Observe`, `Judge`, `Act`, `Stop`, `judge`, `stop if`, `do` (in Observe and Act) |
| `tangdown:Provides` | Endpoints — executed in order | optional | `provides`, `is required`, `do`, `do ... once`, `do ... when`, **`do ... once when`**, **`do ... unless`**, `do ... when … if … % certain`, `with {…}`, `into {name: ctx["k"], …}` |
| `tangdown:Internal` | Internal work (ticks/events) — executed in order | optional | `on`, `every`, `until`, `do` (same forms as Provides) |

Order: Subject → See → Definitions → Rules → Cases → Systems → Provides → Internal. Each statement type belongs only to its designated section — in particular, an execution statement (`do`, `do … once`, a certainty-gated `do`, `run C when X`, `undo`) inside a case is an error, and `run`/`check` (removed) inside an endpoint or Internal body is an error (TGP-020).

Only `tangdown:Subject` is required. `tangdown:Cases`, `tangdown:Provides` and `tangdown:Internal` are each optional, but **a document needs at least one of the three** — a document with none of them is an error (TGP-005). A `tangdown:Cases` section, when present, needs at least one concrete or abstract case (TGP-005). A document without cases — an operation document with only Provides and/or Internal — names in its `do` conditions the cases of other documents of the same package (§Subject). A case of another TANGDOWN package is a `do` condition as `` `alias`.`case` `` (§Provides). `gen` emits no `Checking<Case>` wrapper and no graph for a document without cases.

Each section appears at most once; a repeated section is an error that names the line of the first declaration. `tangdown:Subject` holds exactly one item. A `provides` endpoint and an `on`/`every` trigger need at least one nested item, and a struct `means` at least one `has` field (the `+` in §Parsing grammar).

## Separation of judgment and execution — cases judge, endpoints execute in order

Judgment and execution live in **different sections**:

| Section | Holds | Side effects |
|---|---|---|
| **`tangdown:Cases`** | Pure judgment: required inputs, node registration, defeat and supersede edges. Produces only a verdict | ❌ never — an execution statement in a case is an error |
| **`tangdown:Provides`** (endpoint body) | Numbered steps executed top to bottom: required inputs and `do` statements, each conditioned on a case or unconditional. Cases are never called explicitly — naming a case in a `do` condition is the judgment | ✅ only the endpoint's own `do` statements |
| **`tangdown:Internal`** (trigger body) | Numbered `do` statements executed top to bottom on each tick/event | ✅ only the trigger's own `do` statements |

- A case is pure wherever it is used: **referenced as a rule** (`checking`), used as a `do` condition, or used as an `until` condition — judging it has **zero side effects**. Judgment is purely reused and tested.
- Everything done after a judgment, and everything done to obtain information a judgment needs (e.g. a model lookup), is a `do` statement in an endpoint or Internal body (an unconditional `do` when it must run before any judgment). A step that writes its output to ctx is followed by a later numbered step whose condition case judges with that ctx.
- An endpoint or Internal body is a sequence: a case is judged when it first appears in a condition, so it sees the world changed by the steps before it, and that judgment is reused for the rest of that execution (§Step temporal semantics).

> **Prohibition**: side effects must never leak from judgment. `checking` must never fire execution — otherwise you get the footgun of "I only referenced a judgment, and a robot moved." Keeping every `do` out of Cases makes this hold by construction.

> **Code structure**: one case = one rule func `func(tangine.Context, tangine.Backing) (float64, any)`, one endpoint = one do func `func(tangine.Context, tangine.Backing) error` (§Go code generation).

## Subject (tangdown:Subject)

```
- this document is `<document>` of `<package>`
```
The subject declares the **package name** and the **document name** — as in Go, a package is a directory and a document is a file in it. The old single-name form (`` this document is `x` ``) is a parser error (TGP-020) that points to the new form.

- The **package name** is the `package` clause of the generated Go file as written, so it must be a Go identifier and not a Go keyword, `main` or `_` (TGV-023).
- **Every document in one directory declares the same package name** — a mismatch is an error (TGV-029). A package name that differs from the directory name is a warning (TGL-005).
- **Case, Definition, Rule and Endpoint names are unique within a package** — two documents of one package declaring the same name of the same kind is an error (TGV-030). Package-level names from different documents that become the same Go identifier, or collide with another document's import name, are an error too (TGV-025, reported at the later document).
- **Document names are unique within a package** (TGV-031). The document name labels traces and `once` keys.
- **The generated Go file is named after the document file** — its extension (`.md`, `.geul`) replaced by `.go` (`order.md` → `order.go`, a Hangul file name is not transliterated). A reserved name is an error (TGV-038): the helper file `tangdown_helpers.go` generated into every package, a name starting with `_` or `.` (ignored by the go tool), a name ending in `_test` (a test file), or one ending in `_<GOOS>`, `_<GOARCH>` or `_<GOOS>_<GOARCH>` (a build constraint — the part before the first `_` does not count, so `linux.md` is fine). `x.md` and `x.geul` in one directory are one document (only the `.md` is read), so two documents never generate the same Go file name.
- **Documents of the same package use each other's cases by name, without a See declaration** (like identifiers of one Go package): the `X` of `` checking `X` `` or of a `do` condition `` when `X` `` is looked up in the other documents of the package when this document has no such case.
- Package rules cannot be checked from one document, so the **package check** (`pkg/tangeul/registry` reading a directory's documents together) owns them. Checking a single document (`validate.Validate`) treats it as a one-document package; a document that uses a case from another document of its package is checked through the package check.

External case references in **another** package go through a See-declared **local alias**, `` `alias`.`caseName` `` (analogous to Go's `import x "path"`). See §Cases (`checking`) and §References.

## References (tangdown:See)

```
- see `<alias>` from `<path>`
```

**The kind of a reference is decided by what its path names**, not by where the alias is used (`using` or `checking`):
- **TANGDOWN package**: when, relative to the declaring document's directory, `<path>` is a directory holding TANGDOWN documents (a `.md` with a `## tangdown:` header outside a code block, or a `.geul`), the documents of that directory are the referenced package (a path never names a single file). The plain form is the default — `` see `admin` from `admin` ``; `./admin` is accepted with the same meaning, and so is a path going up (`../admin`). Its cases are judged as `` checking `admin`.`case` ``.
- **Go package**: otherwise `<path>` is the **logical path** of a Go package (§Logical paths below) — the tools resolve it to a Go import path, and the package's rule functions and Spec factories are called as `` `alias`.`Name` ``.
- **When both could apply, the local TANGDOWN package wins**: with a `log` directory of TANGDOWN documents next to the document, `` see `l` from `log` `` names that directory, not the Go package `<module root>/log`.
- Path resolution (relative path → directory → documents, and the generated Go import path) happens only in `pkg/tangeul/registry`. The generated Go import path of a TANGDOWN package is the module path of the nearest `go.mod` above its directory joined with the directory's path relative to that module root — `registry.TangdownImports` computes it and hands it to `gen` as `GenerateOptions.Imports` (as `tangdown gen` does). An `x.md` and an `x.geul` side by side are one document; only the `.md` is read.
- A mismatch between kind and use is an error (TGV-028): calling a function through a TANGDOWN-package alias (`` uses `admin`.`F` ``, `` do `admin`.`F` ``) or judging a case through a Go-package alias (`` checking `log`.`X` ``, the `do` condition `` when `log`.`X` ``). A case missing from the referenced TANGDOWN package is TGV-009, and a path whose directory cannot be read is TGV-032. The kind needs the filesystem, so the package check owns these three.
- Cross-document composition is a Go **cross-package call fixed at `gen` time** (not a runtime dynamic loader): `gen` emits `` `alias`.`Checking<Case>` ``. See §Cases (`checking` · CASE_REF).

`gen` uses the alias itself as the Go import name, so an alias must be a **Go identifier** — a letter (Hangul included) or `_` followed by letters, digits and `_`. An alias with a space or punctuation such as `-` or `.` (`` `account funcs` ``), or the lone `_`, is a `tangdown check md` error (TGV-011). A Go keyword or predeclared identifier (`error`, …) is accepted (imported as `<alias>pkg`, §Provides).

### Logical paths

A See path is a **language-neutral logical path** — elements separated by `/`; a language's own path (a Go import path, a Python module name, …) is never written in the document. Turning a logical path into a language's path is the tools' job (generators and checkers). `tangdown/` and `tangstd/` are built-in prefixes; any other path is **relative to the project root**. The one exception is a package of an independent Go module, written with its full Go path (below):

| Document | Go | Python | TS | Rust | C |
|---|---|---|---|---|---|
| `tangstd/<pkg>` | `github.com/tangine/<standard module>/go/pkg/<pkg>` | `tangstd.<pkg>` | `tangstd/<pkg>` | `tangstd::<pkg>` | prefix `tangstd_<pkg>_` |
| `tangdown/<pkg>` | `github.com/tangine/tangcore/go/pkg/<pkg>` | `tangdown.<pkg>` | `tangdown/<pkg>` | `tangdown::<pkg>` | `tangdown_<pkg>_` |
| any other `a/b` | `<module root>/a/b` | `<package root>.a.b` | `<package root>/a/b` | `<crate>::a::b` | `<prefix>_a_b_` |

- Go resolves by the Go column. The native C, Python, Rust and TypeScript generators document supported references in their respective READMEs.
- `tangdown/<pkg>` names a package inside the tangdown module (the module ships `tangdown/types`). `tangstd/<pkg>` names a standard function package. In Go each package resolves to its fixed standard module: `source` to tangast; `file`, `storage`, `session`, `cache`, `pgtypex` to tangmodel; `auth`, `authz`, `mfa`, `crypto`, `redact` to tangauth; `response`, `client`, `pagination` to tangweb; `approve`, `moderate`, `price`, `policy`, `state`, `feature` to tangbiz; `google`, `mail`, `queue`, `config` to tanginfra; any other to tangstd — e.g. `` see `error` from `tangstd/errors` `` becomes `import errorpkg "github.com/tangine/tangstd/go/pkg/errors"`.
- **The project root is not written in the document; the tool obtains it.** The tangdown CLI uses the module path of the nearest `go.mod` at or above the document (its package directory); yongol uses the manifest's `backend.module`. An application's own packages are therefore written relative to the root, without the module path — with module `example.com/shop`, `bank/core` in `` see `bank` from `bank/core` `` resolves to `example.com/shop/bank/core` and `app/log` to `example.com/shop/app/log`. When the root is unknown (an AST without a path, no enclosing `go.mod`) the path is used as written.
- **A domain-form path is only for an independent Go module.** A path whose first element (before the first `/`) holds a `.` (`example.org/library`) is used as written as the Go import path, and its alias can reference that package's cases, provided endpoints and systems. Two kinds are a parser error (TGP-026). For the Go import path of a built-in package the message names the logical path to write: `tangstd/errors` for `github.com/tangine/tangstd/go/pkg/errors`, `tangdown/log` for `github.com/tangine/tangcore/go/pkg/log`. For a full path with an `internal` element it asks for the path relative to the project root without the module path (`internal/pay` for `<module>/internal/pay`). Relative paths starting with `.` or `..` (`./admin`, `../admin`, `..`) are not affected.
- A TANGDOWN package reference (above) is still **relative to the document's directory** — the root-relative rule applies only when the path does not name a TANGDOWN document directory from the document's directory, i.e. to a Go package's logical path.
- A Go standard library package (`fmt`, …) cannot be named by See — `fmt` too resolves under the root (`<module root>/fmt`). Only functions of a package with `Funcs` are callable (TGV-033), so there is no reason to name the standard library.

## Term definitions (tangdown:Definitions)

Constants (`means`), constructor-backed Specs (`means ... as`), structs (`means` + `has`), syntax-directed JSON string-list Specs, and registry-loaded file Specs. Predicate criteria are owned by Rules through their `with` clause. Basic types (`Text`, `Integer`, `Number`, `Boolean`, `Email`, `Date`, `Time`, `URL`, `Currency`, `Quantity`) are provided by `tangdown/types`.

```
- `credit threshold` means 650 as `credit`.`Threshold`
- `premail domains` means ["gmail.com", "naver.com", "daum.net"]
- `blacklist domains` reads `JSON list` from "./blacklist.json"
- `applicant` means
  - has `annual income` as Currency
  - has `credit score` as Integer
```

An inline list must be exactly one valid JSON `[]string`; `[]` is valid and source order and duplicates are preserved. If the first non-space character is `[`, the notation is reserved: malformed JSON, non-string or nested elements, and trailing tokens are load errors, never a fallback plain constant. Mode-2 rendering emits canonical compact JSON.

The literal rule of a constant value is the same in both editions: a double-quoted literal is a string value, and one left unclosed or followed by more text after its closing quote is an error (TGP-017). An unquoted literal cannot hold a backtick or a control character (TGP-017). Only the KO edition also rejects a spaced Hangul word in an unquoted literal (TGP-017, language-specific — it reads like a particle there). A JSON error in a value starting with `[` (an unclosed one included) is TGP-018.

In a file Definition the loader type is a backtick **name** and the path is one double-quoted **string value** (none, unquoted, two, or unclosed is TGP-018; other text after the path is TGP-015). A consumer `DefinitionLoaderRegistry` resolves the type; the `tangdown gen` CLI registers one loader, `JSON list` (the file holds one JSON array of strings). Every file Definition is loaded exactly once before evaluation or generation; relative paths resolve against the directory of `Document.Path`. A missing registry/type/file or a loader parse failure aborts materialization. The loader returns a portable string-list snapshot: eval fixes it for the compiled session and gen embeds the same values into generated Go. The judgment engine and generated program perform no file IO during a verdict.

## Rules (tangdown:Rules)

**Judgment has three layers.** An atomic judgment is made by a rule function (a Go host function); combining judgments (warrants, rebuttals, exceptions, `don't`, `supersedes`, `checking` another case) is the job of a case; the conclusion comes from evaluate. A Rules entry names one atomic judgment and declares its function, its criteria and its grounds — there is no condition-expression grammar (comparisons, logic, paths, quantifiers). Common atomic judgments such as comparisons use the rule functions of tangstd's `expression` package (`tangstd/expression`).

Rule declarations own the predicate implementation and its predicate inputs. A
rule may be bound into multiple Cases with different roles, levels, and
qualifiers.

```
- `<name>` uses <func> [with <Spec> | {<name>: <value>, …} [and …]] [grounded on <ground>...]
```

```
- `credit ok` uses `expression`.`IsAtLeast` with {value: ctx["credit score"], target: 650}
- `vip grade` uses `expression`.`IsIn` with {value: ctx["grade"], list: ["VIP", "GOLD"]}
- `account rows exist` uses `expression`.`IsNotEmpty` with {value: ctx["users"]}
```

(The See section declares `` see `expression` from `tangstd/expression` ``.) Every input of an `expression` function is `any`: `IsEmpty`/`IsNotEmpty` and `IsTrue`/`IsNotTrue` take `value`; `Equals`/`NotEquals`, `IsGreaterThan`/`IsNotGreaterThan`, `IsLessThan`/`IsNotLessThan`, `IsAtLeast`/`IsNotAtLeast` and `IsAtMost`/`IsNotAtMost` take `value` and `target`; `IsIn`/`IsNotIn` take `value` and `list`. How a Definitions list (`` `x` means ["a", "b"] ``) is passed as the `list` of `IsIn` is not decided yet — for now `list` is an array literal.

**Combination belongs to cases.** Joining atomic judgments with "and / or / not" is written with a case's general, counter and except rules, its `don't` and `supersedes` edges, and `checking` another case (§Cases). Quantifiers ("any", "all") are also expressed as case combination (the tangine graph). Use `` checking `good` for all `item` in ctx["items"] `` or `` checking `bad` for any `item` in ctx["items"] `` with any node role. All takes the minimum verdict (+1 on empty input), Any the maximum (−1 on empty input). Both retain ordered evidence, propagate errors and preserve the acyclic case graph.

```markdown
## tangdown:Provides

- provides `inspect`
  1. for each `item` in ctx["items"]
    1. do `save` with {value: ctx["item"]} when `good`
```

Only Provides accepts ordered, nested each bodies. A single context key must hold an array or slice. Missing or invalid collections fail. Empty input executes no actions. Each iteration reads parent bindings and has local writes and its own case cache. Objects are shared by reference. The first error stops execution. Once guards persist by position, so preserve order on retries. GEUL stream encoding is unavailable for these constructs.

**Removed forms.** The expression rule `` `n` when <condition> `` (KO `` <조건> `n` 이다 `` / `` 다음이면 `n` 이다 ``) and its whole expression grammar — the comparison operators (`is empty`, `is not empty`, `equals`, `is in`, `is greater than`, `is less than`, `is at least`, `is at most`), `and`/`or`/`either`/`not` inside a rule condition, dotted data paths, `` spec `X` ``, the host value call `` result of `f` ``, the host predicate `` `f` holds ``, and the `any of … as … satisfies` quantifier (with the reserved `all`/`count`/`sum`) — no longer exist. A Rules entry `` `n` when … `` is a parser error (TGP-020); any other Rules entry that is not `` `n` uses … `` is TGP-013.

**Bool and graded rules.** A `checking` composition preserves the child verdict in `[−1, 1]`.
An execution condition tests whether this value is positive. A host rule
function has the signature `func(tangine.Context, tangine.Backing) (float64, any)`
(positive means the rule holds). The code generator binds the host function
as-is, and the reference evaluator (`eval`) uses the same signature: its
`Resolver` returns `(float64, any)` predicates and `CompileDocument` yields
closures that pass the verdict through, so a graded host rule can be checked
through `eval` as well. The old `(bool, any)` signature is deprecated and will
be removed in the next cleanup.

`with` and `grounded on` are predicate properties and therefore belong to the
Rules declaration. A Case that cites the rule does not repeat these properties.

- **Execution binding** — predicate execution is **not built into the engine** (`github.com/tangine/tangine/go/pkg/tangine`). The implementation provides a **reference evaluator** (`eval`): a consumer loads a document, injects a host-function `Resolver`, and binds each `tangdown:Rules` entry to a `func(tangine.Context, tangine.Backing) (float64, any)` that receives the rule's `with` Specs. A bare (alias-less) function name resolves to a document rule of that name first, then to the `Resolver`. The code generator (`gen`) is the other path: it registers the host function directly in each case graph.

### Rule arguments — `{…}` in the `with` clause

A host rule (`uses`) takes named arguments — values read from ctx when the rule is evaluated, and constants — through a `{…}` block in its `with` position. There is no new statement form: the `with` clause accepts a `{…}` block instead of, or together with, definition terms.

```markdown
- `password matches` uses `auth`.`VerifyPassword` with {password-hash: ctx["user"]["password-hash"], password: ctx["request"]["password"]}
- `block ip` uses `policy`.`IsIPBlocked` with `blocklist` and {ip: ctx["request"]["ip"]}
```

- **The block follows the rules of `do` arguments** (§do arguments and output): the name rule, a repeated name is an error, the top-level `{}` is rejected, and a value is a `ctx[…]` reference (one or two levels), a JSON literal (string, number, `true`/`false`, `null`), or a nested object/array within the same depth limits. A `ctx[…]` reference may stand anywhere in the block — as a top-level value or inside a nested object or array (`{claims: {id: ctx["u"]["id"]}, items: [{a: ctx["x"]}, ctx["y"]["z"]]}`); the depth limits still apply.
- **Together with definition terms** it is joined with `and`, as terms are today (`` with `blocklist` and {…} ``). A `with` clause holds at most one `{…}` block.
- **Where it is accepted**: every statement that takes a `with` clause — a `tangdown:Rules` entry `` `n` uses <func> with … ``, and a Case node's `using … with …`, which is accepted only as legacy migration input (§Node registration). A `checking` node takes no `{…}` (TGV-022).
- **Generation**: each entry of the block becomes one `tangine.InSpec`, passed to `.With(…)` along with the definition-term Specs, with the same value encoding as `do` arguments (every ctx reference, top-level or nested, is carried in `Value` as `tangine.CtxRef{Path: …}` and resolved against the evaluating Context when the rule function reads it — `nil` if missing; JSON literals and nested values as `Value`). The rule function reads them with `tangine.Arg`/`OptArg`.
- **`Funcs` check**: a block name that is not an `in:` name of the function's Usage is an error (TGV-036, §Go code generation, Callable functions).

## Cases (tangdown:Cases) — judgment

An **abstract case** requires a judgment from the consumer. Declare it without a body under `tangdown:Cases` in the framework document.

```md
- define the case of `SubmissionPassed`
```

The consumer supplies `` in case of `SubmissionPassed` `` and its judgment body in the same package. A document may contain only abstract cases. Each abstract name may be declared once and must have exactly one concrete case in that package, even when unused. A case in an imported package cannot satisfy it.

Use the name as usual in `checking` clauses and endpoint conditions. Check and generate the documents together. Only the implementation emits a graph. Abstract cases currently require Markdown and cannot be saved to `.geul`.

**Cases only judge.** A case body holds only required inputs, node registration, and defeat/supersede edges. Execution statements — `do` (with or without arguments/output), `do … once`, a certainty-gated `do`, `run C when X`, and `undo` (compensation) — are an error inside a case (TGP-020). Whatever is done after a judgment, and whatever is done to obtain information a judgment needs, is written as a `do` statement in a `tangdown:Provides` endpoint body or a `tangdown:Internal` body (§Provides, §Internal).

Use bullets for optional case properties before the numbered body. Number case rules and edges, endpoint steps and internal steps consecutively from 1.

### Case declaration

```
- in case of `<name>`
  1. `<field>` is required
  2. `<field>` is required as <Type>
```
Case names conventionally follow the `can ...` question form. `is required` declares a required context field (`as <Type>` adds its type); in an endpoint body it is checked at its position at run time — a missing field stops the execution with `tangdown.ErrRequired` (§Provides).

### Node registration

Each line below is one item of a case body:

```
1. `<name>` is a general rule
2. `<name>` is a counter rule qualified <float>
3. `<name>` is a counter rule qualified <float>, level fail
4. `<name>` is an except rule, level review
5. `<name>` is a general rule checking <other-case>
6. `<name>` is a general rule checking <other-case> qualified <float>
7. `<name>` is a general rule checking `<alias>`.`<other-case>`
8. `<name>` is a general rule using <func>
9. `<name>` is a counter rule using <func> with <Spec> qualified <float> grounded on <ground>
```

The `using`/`with`/`grounded on` node forms (the last two lines) are legacy input
accepted for migration. New canonical documents declare those predicate
properties in `tangdown:Rules` and cite the same name here with only role,
qualifier, and level. If a Rules declaration exists, repeating its predicate
properties in a Case is a load error. `checking` remains a Case-owned
composition form. The legacy `with` clause takes a rule-argument `{…}` block the
same way a Rules entry does (§Rule arguments).

`qualified <float>` is the node's weight `q` (`.Qualifier(q)`), a number in
`[0, 1]` with at most four decimal places (GEUL carries it as a SIGNED-DECIMAL
at four places). A value outside the range or a finer one is a load error — the
parser rejects the literal and `Validate` rejects such a value in an AST that
arrives another way. The authored spelling (`0.80`) is kept in the `.geul`
SOURCE and comes back byte-for-byte in mode-1 decoding; mode-2 rendering prints
the shortest decimal (`0.8`).

> **Cross-document `checking` and `.geul`**: the parsers (en/ko) and renderers
> accept `` checking `alias`.`case` `` and `gen` compiles it, but the `.geul`
> stream cannot carry it yet — the GEUL TOULMIN NODE `F_CHECK` field is a REF to
> a case record of the same document, with no slot for another document's case.
> `tangdown encode` therefore fails on such a node with an explicit error. Until the
> GEUL grammar grows a cross-document case reference, cross-document composition
> is reachable only from an in-memory AST (`parser.ParseSource` for English,
> the `Doc.AST` of `ko.KoCodec{}.Encode` for Korean → `gen`).

| Node | Engine | Meaning (when it attacks) |
|---|---|---|
| `general rule` | Rule (Warrant) | claim (as an attacker it acts as a rebuttal) |
| `counter rule` | Counter (Rebuttal) | rebuttal — subtracts from the target's numerator and adds to its denominator; one full rebuttal brings a full warrant to `0`, it does not reverse it |
| `except rule` | Except (Defeater) | exception — gates the target's applicability; one full exception brings it to `−1` |

`, level fail` / `, level review` is an optional trailing modifier on a node
(after `using`/`checking`/`qualified`) that pins the node's **crisp reporting level** for
reins-style aggregation (any Fail → FAIL, else any Review → REVIEW, else PASS).
It compiles to `.Level(tangine.Fail)` / `.Level(tangine.Review)`. When omitted,
nothing is emitted and the engine's role-based default applies — so documents
without the modifier are byte-for-byte unchanged.

`grounded on <ground> [and <ground>]*` is an optional trailing modifier (after
`using ... [with ...][qualified ...]`) that records the **external ground-fact
names** this rule's function resolves at evaluation time — e.g. a network lookup
behind a predicate. It compiles to `.Grounds("<ground>", ...)`. It is a
**different axis** from `with`: `with` fixes a judgment-criteria spec at
declaration time, whereas `grounded on` names an external fact resolved at
evaluation time.

| Clause | Nature | Timing |
|---|---|---|
| `with <Spec>` | judgment-criteria spec | fixed at declaration time |
| `grounded on <ground>` | external fact resolved at evaluation time | evaluation time — a different axis |

`checking <case>` is **judgment composition** — using another case's verdict as a rule. It **compiles to Evaluate** and fires no side effects. Circular references are forbidden. The target is a `CASE_REF` (the same grammar as `FUNC_REF`): a bare local `` `case` `` names a case in the same document or, failing that, in another document of the same package, and an alias-qualified `` `alias`.`case` `` names a case of another TANGDOWN package reached through a See-declared local alias. A cross-document reference **compiles to a Go cross-package call fixed at `gen` time**: `gen` emits `` `alias`.`Checking<Case>` `` — a call into the exported wrapper the referenced document's own `gen` output publishes for that case — and adds an import of the referenced document's generated package (its import path derived by the registry from the referenced package directory; see §References). Every case is externally addressable, so a document exports a `Checking<Case>` wrapper for **each** of its cases, whether or not it checks them itself. Cross-document cycles (A's case checks B's case checks A's case) are rejected by the package check (`registry.DiagnosePackage`, TGV-027) before `gen` runs. (The `.geul` stream cannot yet carry a cross-document reference — see the note under §Node registration.)

> **One claim per Go case.** Every node must have an attack path to the same terminal general rule. Its continuous verdict supplies the case judgment for `checking`, `until` and conditional steps. Put independent claims in separate cases. Both `tangdown check md` and `tangdown gen` reject violations with TGV-027. Supersession does not count as an attack path. Allowing cycles still requires one terminal claim.

### Judgment terms — applies, prevails, a_eff

Three distinct conditions are used below; the word "Active" alone is not used for them.

| Term | Condition | Engine | Used for |
|---|---|---|---|
| **applies** | the rule's own verdict `b > −1` | `TraceEntry.Activated` | a node that does not apply is `−1` and its attackers are not evaluated. A node that can receive support evaluates its incoming signals even when its own verdict is `−1` |
| **prevails** | applies **and** final verdict `> 0` (certainty above 50%) | `Activated && Verdict > 0` | a case is established (`checking`, `until`, the condition of a `do` statement) when its single claim prevails |
| **effective applicability `a_eff`** | `(b+1)/2 · Π_except (1 − F·max(0, v_k))` (without support) | `EvalResult.Applicability` | a superseder excludes while its `a_eff > 0` |

The verdict of a node with own verdict `b`, qualifier `q`, supports `i ∈ P`, rebuttals `j ∈ R` and exceptions `k ∈ E` (each edge with force `F`, default 1) is given below. `α` is Alpha and `n` is the exponent, both 1 by default. The final verdict `v` of an edge's source node becomes a signal only when positive.

```
z_x     = max(0, v_x)                    signal
S       = Σ_{i∈P} F_i · z_i^n            support
A       = Σ_{j∈R} F_j · z_j^n            rebuttal
G       = Π_{k∈E} (1 − F_k · z_k)        exception: applicability gate
u       = (α·b + S − A) / (α + S + A)
verdict = q · G · (1 + u) − 1
a_eff   = G · (α·(b + 1)/2 + S) / (α + S)
```

This has the same form as divisive normalization, found in biological neural networks. Dividing by the sum of the incoming signals keeps `u` within `[−1, 1]` however many signals arrive. The shared form does not mean that the engine reproduces a neural implementation or its time course.

A `strict` node ignores its incoming signals. Whether an attacker is a rebuttal or an exception is decided by **the attacker's role** (`except rule` → exception, anything else → rebuttal), not by the edge: the same `don't`/`attacks` statement adds to the rebuttal sum `A` from a counter rule and multiplies the gate `G` from an except rule.

### Defeat edges (don't / do not / attacks ... with force)

```
1. don't `<target>` when `<attacker>`
2. `<attacker>` attacks `<target>` with force <F>
3. `<supporter>` supports `<target>`
4. `<supporter>` supports `<target>` with force <F>
```
While the attacker's final verdict is positive, it attacks the target. A `supports` edge strengthens the target instead. `do not` is equivalent to `don't`.

| Form | Force | GEUL | Engine |
|---|---|---|---|
| `` don't `<target>` when `<attacker>` `` (omitted) | 1 | ATTACKS, `F_FORCE` off | `attacker.Attacks(target)` |
| `` `<attacker>` attacks `<target>` with force <F> `` (explicit) | `F` | ATTACKS, `F_FORCE` on + SIGNED-DECIMAL | `attacker.Attacks(target, F)` |
| `` `<supporter>` supports `<target>` `` (omitted) | 1 | none — `tangdown encode` is an error | `supporter.Supports(target)` |
| `` `<supporter>` supports `<target>` with force <F> `` (explicit) | `F` | none — `tangdown encode` is an error | `supporter.Supports(target, F)` |

- **Force** `F` scales one attack: the attacker's signal `max(0, v)` is multiplied by `F` before it enters the rebuttal sum (rebuttal) or the gate (exception) — §Judgment terms. It is a property of the edge; do not confuse it with a node's Strength (defeasible/strict) or its qualifier.
- `F` is a number in `[0, 1]` with at most four decimal places. A value outside the range or a finer one is a load error (the parser rejects the literal; `Validate` rejects such a value in any AST).
- The explicit form always records its force — `with force 1` and `with force 1.0` set `F_FORCE` and stay the explicit statement on every round trip; only `don't` leaves it off.
- **Spelling and round trips.** The `.geul` stream stores the force as a SIGNED-DECIMAL with trailing zeros trimmed, so `0.50` and `0.5` are the same value there. The authored bytes are not lost: the whole source is kept in the stream's SOURCE record, and mode-1 decoding (`tangdown decode`) replays it byte-for-byte, `0.50` included. Mode-2 decoding (`tangdown decode --locale en|ko`) regenerates each statement from the AST and prints the shortest decimal (`0.5`, `1`). This is the same rule `qualified` follows.

### Supersede edges (supersedes)

```
1. `<superseder>` supersedes `<superseded>`
2. supersede in order: `<highest>` > `<next>` > `<lowest>`
```
While the superseder's effective applicability `a_eff > 0` (§Judgment terms — its
own applicability after its exceptions; rebuttals against it do not count), the
superseded node is **crisply excluded from the tally** (it never enters the
verdict computation — only its trace is marked Excluded). An excluded node
keeps its own power to exclude. → `superseder.Supersedes(superseded)`

| Edge | Effect | Engine |
|---|---|---|
| `don't <y> when <x>` / `<x> attacks <y> with force F` | graded: a rebuttal `<x>` lowers `<y>` through both numerator and denominator, an exception `<x>` gates `<y>`'s applicability (enters the tally) | `x.Attacks(y[, F])` |
| `<x> supports <y>` / `<x> supports <y> with force F` | graded: a positive verdict of `<x>` enters the support sum and strengthens `<y>` (enters the tally) | `x.Supports(y[, F])` |
| `<x> supersedes <y>` | crisply excludes `<y>` from the tally while `a_eff(x) > 0` (deterministic priority) | `x.Supersedes(y)` |

The priority-chain form requires at least three distinct names. It is parser
syntax sugar: for names `N[0] ... N[n-1]`, it expands every pair `i < j` to
`N[i] supersedes N[j]`, in that order. Duplicate same-direction edges are
deduplicated with the first declaration retained; a repeated name in one chain
is a load error. The first expanded edge retains source-sugar metadata so a
codec can reproduce the chain statement; graph generation uses only the
expanded pairs.

Like defeat edges, supersede edges must reference nodes registered in the same
case and must not form a cycle (validated independently of the Attacks graph).

### Rebuttal cycles (Go)

Each property is optional and may appear once, in any order before the numbered body. Cycles are disabled by default. Alpha and exponent default to 1 and accept finite positive decimals independently, including in acyclic cases. Each rebuttal contributes its force times `max(0, verdict)^exponent`. Alpha weights the node's own verdict in both numerator and denominator (§Judgment terms). Neither affects exceptions.

```markdown
- in case of `advance`
  - Cycles are allowed.
  - Alpha is 1.5.
  - Exponent is 2.
  1. `free` is a general rule
  2. `obstacle` is a counter rule
  3. `noise` is a counter rule
  4. don't `free` when `obstacle`
  5. don't `obstacle` when `noise`
  6. don't `noise` when `obstacle`
```

Both weighted attacks and `don't` generate `Attacks`. The claim stays outside all cycles. Exception cycles, supersession cycles and recursive case calls remain invalid. Supersession does not provide a path to the claim.

The engine updates each cyclic component synchronously from the previous round, reusing rule outputs. Convergence requires every node to be within `1e-12` of its equilibrium value. Failure to converge after 4,096 rounds returns an error. English and Korean Markdown support this declaration for Go generation. Binary `.geul` encoding rejects it.

## Provides (tangdown:Provides) — endpoints, executed in order

The **entry points** this Subject exposes externally. Judgment lives in Cases; execution lives in the endpoint body (and in Internal bodies, §Internal). **An endpoint body runs top to bottom, in order**, so it is written with numbered items (`1. `, `2. `, …) only — a `- ` item there is an error. Execution statements (`do`) are written only in an endpoint or Internal body. **An endpoint body holds `is required`, `do` and `for each` statements** — `` run `C` `` / `` check `C` ``, which called a case explicitly, are removed: they are an error in an endpoint body and in an Internal body (TGP-020). Naming a case in a `do` statement's condition is the judgment. The document's location determines the mode of provision:

| Location | Provision mode | Go translation |
|---|---|---|
| `commands/` | CLI command | Cobra subcommand |
| `services/` | HTTP endpoint | `http.HandleFunc` |
| `documents/` | package public func | exported func |

### Endpoint declaration

```
- provides `<name>`
  1. `<field>` is required
  2. `<field>` is required as <Type>
  3. do `<func>`
  4. do `<func>` once
  5. do `<func>` when `<case>`
  6. do `<func>` once when `<case>`
  7. do `<func>` once when `<case>` if at least <N>% certain
  8. do `<func>` unless `<case>`
  9. do `<func>` [once] [with {<name>: <value>, ...}] [into {<output name>: ctx["<key>"], ...}] [when `<case>` [certainty clause] | unless `<case>`]
```

| Syntax | Meaning |
|---|---|
| `` provides `<name>` `` | Endpoint declaration. Called externally as `` subject.`name` ``. Opens the block "if this endpoint is performed, [carry out its body in order]" — the same family as a case's `in case of` |
| `` `<field>` is required `` | Required input, checked at its written position. Rejected if absent (`tangdown.ErrRequired`) |
| `` do `<func>` `` | Unconditional: always executes the **leaf action** (func) |
| `` do `<func>` when `<case>` `` | If the case is established (verdict > 0), executes the func |
| `` do `<func>` once when `<case>` `` | Same as above, but **at most once per ctx lifetime** (§once) |
| `` do `<func>` once when `<case>` if at least 75% certain `` | Same as above, gated by the certainty of the case's verdict |
| `` do `<func>` unless `<case>` `` | If the case is **not** established (verdict ≤ 0), executes the func — the rejection form |
| `` do `math`.`Sum` once with {list: ctx["list"], key: "money"} into {total: ctx["total"]} when `<case>` `` | `do` with named arguments and an output block (function output `total` written to ctx key `total`) — §do arguments and output |

- **The condition is a case.** The condition `` `C` `` of a `do` statement is the name of a case in the same document or, failing that, in another document of the same package — not the name of a node inside a case (an unknown case is a `tangdown check md` error). An alias-qualified `` `alias`.`case` `` (`` do `F` when `admin`.`can manage` ``) names a case of the TANGDOWN package the See alias refers to; it is checked like `` checking `alias`.`Y` `` in a case body: the alias must be declared in See (TGV-010), it must be a TANGDOWN-package alias (TGV-028), and the package must have that case (TGV-009 — the last two in the package check). `gen` calls that package's `` `alias`.`Checking<Case>` ``. `` when `C` `` fires the `do` if case `C`'s verdict is `> 0` (the case is established, §Judgment terms).
- **Unconditional `do`.** Without `when`/`unless` a `do` always fires: `` do `F` ``, `` do `F` once ``, `` do `Session`.`FindByID` with {id: ctx["me"]["sid"]} into {sess: ctx["sess"]} ``. A lookup that obtains information a later judgment needs is written this way. A certainty clause or `unless` needs a condition case, so either one on an unconditional `do` is an error.
- **A case is judged once per endpoint execution.** A case is judged when it first appears in a condition — after the earlier steps (e.g. information-gathering `do`s) have finished — and its result (verdict and evidence) is reused until that endpoint execution ends. A later `do` that changes ctx does not cause re-judgment. Several steps conditioned on the same case (positive or negated) share the first judgment.
- **Reusing rule results is the engine's job.** Generated code registers named host rule functions directly (`g.Rule(alias.F)`, so traces keep the original function name), and the tangine engine remembers the result of the same function evaluated with Specs of equal value (ctx references compared by their resolved values) — several cases using the same rule with the same inputs (for example an expensive bcrypt password check) compute it once. The memory is cleared on every ctx write (`MapContext.Set`, a `do`'s outputs, …), so a case first judged after a `do` changed ctx re-evaluates its rules against the new ctx. What happens once per execution is the **case verdict** (above).
- **Negated condition.** `` unless `C` `` fires the `do` if case `C`'s verdict is `≤ 0` (the case is not established). There is no separate rejection statement — **rejection = negated condition + `do`**. A negated `do` may carry `once`, arguments and an output, but **not** a certainty clause (error).
- **`is required` is checked where it is written.** The `is required` items and the `do` statements of a body form one sequence in line order: `` `f` is required `` checks ctx for `f` when execution reaches that step and, if it is absent, stops the endpoint with `tangdown.ErrRequired`. A later `is required` can therefore check a value an earlier `do` wrote to ctx.
- **Stopping.** If a `do` returns an error, the endpoint stops right there and returns that error — later items are not executed. A `do` that itself fails behaves the same. Rejection example: `` do `error`.`Response` with {code: 403, message: "exam_close"} unless `can take exam` `` — `error`.`Response` is a host function; it returns an error and so stops the endpoint. Rejection functions such as `error`/`Response` are provided by the application (host); tangdown does not create them.
- **`undo` (compensation)** is not accepted in a case, and since its form and meaning in an endpoint are not decided, it is not accepted in an endpoint or an Internal body either (error, **decision pending**) — §undo.

```
## tangdown:Provides
- provides `take exam`
  1. `examinee` is required
  2. do `Session`.`FindByID` with {id: ctx["me"]["sid"]} into {sess: ctx["sess"]}
  3. do `error`.`Response` with {code: 403, message: "exam_close"} unless `can take exam`
  4. do `exam`.`Start` once with {exam: ctx["exam"]} into {session: ctx["session"]} when `can take exam`
```

`error` is declared in See as `` see `error` from `tangstd/errors` ``. An alias may equal a Go keyword or a Go predeclared identifier (`error`, `string`, `len`, `nil`, …): `tangdown gen` imports such a package under the name `<alias>pkg` (e.g. `errorpkg`). Function names are Go function names as written (`Response`).

Read by an auditor: "To take an exam — the examinee is required. Look up my session by its id and write it to ctx. If the exam cannot be taken, reject with exam_close and stop. If it can be taken, start the exam **once** and write the session to ctx."

### do arguments and output

A `do` statement has one form: `` do <func> [once] [with {<name>: <value>, …}] [into {<output name>: ctx["<key>"], …}] [when `C` [certainty clause] | unless `C`] ``. Order: function ref, `once`, `with {…}`, `into {…}`, `when`/`unless`, certainty clause; either of `with`/`into` may stand alone, and the whole condition may be left out.

```
1. do `math`.`Sum` once with {list: ctx["list"], key: "money"} into {total: ctx["total"]} when `C`
2. do `math`.`Sum` with {list: ctx["list"]} when `C`
3. do `Time`.`Now` into {now: ctx["now"]}
4. do `F`
5. do `F` once
6. do `F` once when `C` if at least 75% certain
7. do `error`.`Response` with {code: 403, message: "exam_close"} unless `C`
8. do `auth`.`IssueToken` with {claims: {id: ctx["user"]["id"], email: ctx["user"]["email"], sid: ctx["user-sessions"]["id"]}}
9. do `F` with {items: [{a: 1}, {a: ctx["x"]}], tags: ["new", ctx["tag"]]}
10. do `auth`.`NewOpaqueToken` into {token: ctx["mt"], hash: ctx["mt-hash"]}
```

- **Arguments** are named arguments `{name: value, …}` written in JSON plus two extensions (unquoted keys, and ctx references `ctx["a"]["b"]`) — every other literal rule (string escapes, number sign/fraction/exponent, …) is standard JSON (RFC 8259). The name is unquoted (letters, digits, `_`, `-`; starting with a letter or `_`, not ending with `-`). Input and output names are lowercase kebab-case by convention (`token-hash`) — they must match the `in:`/`out:` names of the referenced package's `Funcs` Usage. They are named, so order carries no meaning (rendering alone follows source order). A repeated name is a `tangdown check md` error; the top-level `{}` is not accepted. **This is the only argument form** — there is no single-literal positional argument.
- A **value** is a scalar or a nested object/array. A scalar is a ctx reference or a JSON literal. A ctx reference is `ctx["key"]` or `ctx["key"]["key"]` (read at run time; one or two levels — a third level such as `ctx["a"]["b"]["c"]` and an empty key `ctx[""]` at either level are errors). A JSON literal is a string `"money"` (JSON escapes `\"`, `\n`, `\u00e9`, …), a number (`403`, `-1`, `0.5`, `-1.5e3` — a leading zero, a `+` sign or `.5` are errors, as in JSON), `true`/`false`, or `null`. An integer (a number without `.`, `e` or `E`) is passed as `int64`, any other number as `float64`, `true`/`false` as `bool`, and `null` as `nil`. An integer outside `int64` and a number with no finite `float64` value (`1e400`) are generation errors.
- **Nested values and depth.** The argument block `{…}` itself is level 1.
  - Level 2 (a value of the argument block) is a scalar, an object `{name: value, …}` or an array `[value, …]`.
  - The values of a level-2 object are scalars only.
  - The elements of a level-2 array are scalars or objects. Such an element object is level 3, and its values are scalars only.
  - Anything deeper is an error: an object in an object in an object (`{a: {b: {c: 1}}}`), an array in an array (`{a: [[1]]}`), an array in a level-2 object (`{a: {b: [1]}}`), an object or array in a level-3 object (`{a: [{b: {c: 1}}]}`, `{a: [{b: [1]}]}`).
  - Nested object keys follow the argument-name rule (unquoted, kebab-case), and a key repeated within one object is an error. A nested empty `{}` / `[]` is accepted (`{filter: {}, ids: []}`) — only the top-level `{}` is rejected.
  - Valid: `{claims: {id: ctx["user"]["id"], email: ctx["user"]["email"]}}`, `{tags: ["a", ctx["tag"], 3, -0.5, true, null]}`, `{items: [{a: 1}, {a: ctx["x"]}]}`, `{filter: {}}`. Invalid: `{}`, `{a: {b: {c: 1}}}`, `{a: [[1, 2]]}`, `{a: {b: [1]}}`, `{a: [{b: {c: 1}}]}`, `{a: {x: 1, x: 2}}`, `{a: {"x": 1}}`.
- The **output** is a json-like output block `into {<output name>: ctx["<key>"], …}`: each entry writes one function output to one ctx path (`into {token: ctx["mt"], hash: ctx["mt-hash"]}` writes output `token` to `"mt"` and `hash` to `"mt-hash"`). There is one or more entries, and a single output uses the same form (`into {total: ctx["total"]}`). Rules:
  - an output name (key) follows the argument-name rule (`{token-hash: ctx["sess"]}`); the same output name twice is an error;
  - a value is a ctx reference only — one or two levels (`{token: ctx["user"]["token"]}`); a third level and an empty key are errors; JSON literals (strings, numbers, `true`/`false`, `null`) and nested objects/arrays are errors;
  - the same path twice is an error (`{a: ctx["x"], b: ctx["x"]}`), and so are overlapping paths — a whole key together with a second-level path under it (`{a: ctx["x"], b: ctx["x"]["y"]}`, in either order);
  - an empty output block `{}` is an error;
  - the old form `into ctx["key"] as name` is not accepted (parser error, TGP-020).
- The `with` of a rule declaration (`` uses … with `term` ``, `uses … with {…}`) is a separate clause that injects Specs into a rule (§Rule arguments); only the `{…}` value grammar is shared.
- **AST**: an endpoint's `do` statements are carried in `ast.Endpoint.Execs []ast.Exec` (source order). `Exec.Node` is the condition case name (empty for an unconditional `do`) and `Exec.Unless` the negated condition. Arguments are `Exec.Args []DoArg` (Name, Kind `ctx`/`string`/`number`/`bool`/`null`/`object`/`array`, Value, Sub = second-level key, Items `[]DoArg` = nested entries — object fields are named, array elements have Name `""`), the outputs are `Exec.Outputs []DoOutput` (source order; each Key, Sub, Name), and `once` is `Exec.Once`. The order among an endpoint body's `is required` and `do` items is carried by line numbers (`Line`) and the document block order (`doc.Doc.Blocks`).
- **Canonical rendering** (mode 2) writes block entries and elements in source order joined by `, ` (`into {token: ctx["mt"], hash: ctx["mt-hash"]}`).
- **Round trips.** The KO surface writes the same statement as `` `C` 면 한 번만 {list: 맥락["list"], key: "money"} 로 `math`.`Sum` 해서 {total: 맥락["total"]} 에 쓴다 ``, the negated condition as `` `C` 가 아니면 … ``, and an unconditional `do` without the condition clause (`` `F` 한다 ``, `` 한 번만 `F` 한다 ``). The argument and output blocks have the same shape in both locales, so a `do` with arguments (nested included), outputs, a negated condition or no condition round-trips between EN and KO.

> **Implementation note (function signature)**: functions referenced by `do` follow the Go signature `func(ctx tangine.Context, backing tangine.Backing) error`. Arguments and outputs reach the function as `tangine.Backing` of `tangine.InSpec`/`tangine.OutSpec` (§Go code generation); the function reads inputs with `tangine.Arg`/`OptArg` and writes its outputs with `backing.Set`.

> **Not yet available**: the `.geul` stream has no slot for an endpoint or Internal `do` statement, so `tangdown encode` rejects it with an explicit error.

### Certainty clause

`if at least/above/less than/at most <N>% certain` gates a `when` condition on the certainty of the condition case's verdict (§verdict → percent conversion). `N` is an integer from 0 to 100; a larger value is a parser error. The gate compares the condition case's verdict — the `float64` of the case's rule func, the final claim verdict (§Go code generation). Because a `do` fires only when its case is established (above 50%, verdict > 0), the meaningful range is `(50%, 100%]`: `at most N%` / `less than N%` with `N ≤ 50` never pass, and `at least N%` / `above N%` with `N ≤ 50` always pass. `tangdown check md` (`validate.Lint`) warns about both. A certainty clause combined with `unless`, or on a `do` without a condition, is an error.

### The once modifier

```
1. do `<func>` once
2. do `<func>` once when `<case>`
3. do `<func>` once when `<case>` if at least 75% certain
4. do `<func>` once unless `<case>`
```

**Fires at most once per ctx lifetime.** The guard belongs to the `do` statement of its endpoint (or Internal body). An endpoint called once per request gets a fresh ctx per request, so `once` there means once per request; when the same ctx is reused across calls, `once` means once for that ctx's lifetime.

- **When it's consumed**: the `once` guard is consumed **only after the firing succeeds**. If the function errors or the certainty gate blocks it, it is not consumed — a later call with the same ctx retries it.
- **Composable with the certainty clause**: `once` comes first, the certainty clause after. Consumption occurs only after passing the gate and firing/succeeding.
- **Guard key**: the ctx key is `once:<subject>.<endpoint>#<n>`, where `<n>` is the 0-based index of the `do` among the body's `do` statements (an Internal body uses its generated function name for `<endpoint>`; the previous case-attached form used `once:<subject>.<case>.<node>#<n>`).

Why `once` is needed: whenever a body runs again with the same ctx (an Internal tick shares ctx across ticks; an endpoint may be called again with the same ctx), a `do` whose condition case is still established — or that has no condition — fires again. In a coffee robot, sensors naturally update the world so the next step's condition catches it, but in transfers or filings there is no such sensor — every re-run becomes a duplicate transfer or duplicate filing. `once` blocks this accident with a single grammar word.

### undo — not accepted (decision pending)

`undo` (compensation) is recognized by the parser but rejected everywhere: inside a case (Cases only judge) and inside an endpoint or Internal body (its form and meaning there are **decision pending**). Until it is decided, a `do` that fails after earlier steps have executed leaves those earlier effects in place — the endpoint stops and returns the error, and nothing is compensated automatically. A rejection (`unless`) and compensation are different things: the former is one branch of the normal path; the latter would answer an abnormal termination partway through execution.

### Execution order determinism

Judgment is pure: the items of a case body are numbered, but the verdict is the same regardless of evaluation order.

Execution is different:

- **An endpoint or Internal body executes in its numbered order, top to bottom.** Each step runs only after the previous step has finished; an `is required` step is checked at its position.
- A case is judged when it first appears in a condition and that judgment is reused for the rest of that execution (§Provides).
- A `do` whose condition does not hold is **skipped**, and execution moves on to the next step (not holding is not an error, so it does not stop).
- A `do` that returns an error (or fails) **stops** the execution, which returns that error; later steps do not run.
- **Parallelizing execution is forbidden.** If the order of side effects becomes nondeterministic, claims of determinism and auditability break — for reproducibility and auditability to hold, the same document and the same world must always produce the same execution sequence.

### Step temporal semantics — each step sees the world left by earlier steps

A case is judged **when it first appears in a condition**, so that judgment **sees the ctx/world as changed by the steps before it.** The result (verdict and evidence) is then reused until the endpoint execution ends: a later `do` that changes ctx does not cause re-judgment, and every step conditioned on the same case (with `when` or `unless`) shares the first judgment. The coffee example depends exactly on this — the timeline of one `make coffee` call:

```
1  can place cup judged      → order received prevails (no cup yet) → placeCup executes → world changes: cup is placed
2  can pour water judged     → cupIsPlaced sensor sees step 1's result → pourWater executes
3  can brew espresso judged  → waterIsPoured is true → extractShot executes
4  can serve coffee judged   → serve executes
5  can serve coffee reused (judged in step 4, not again) → log.CoffeeStatus executes
```

Step 2's judgment comes **after** step 1's execution. Auditors must not read this as "all judgments precede all executions" — judgment and execution interleave step by step. This is not a bug but a design: a later step must be able to judge based on the results of earlier execution for a staged process to be expressed in one endpoint. A step whose condition does not hold (e.g. a slow sensor update) is skipped and the next step follows.

### Go code generation

- **One case = one rule func** `func(tangine.Context, tangine.Backing) (float64, any)`, exported as `Checking<Case>`. It returns the claim verdict and the claim rule’s evidence.
- **One endpoint = one do func** `func(tangine.Context, tangine.Backing) error` that executes the body in order: it checks each `is required` at its position, judges each condition case once (at its first reference) and reuses the verdict (rule-function results are remembered by the tangine engine), fires the `do`s whose condition holds, and returns the first error.
- The `once` guard key is `once:<subject>.<endpoint>#<n>` (`<subject>` is the document name), where `<n>` is the 0-based index of the `do` among the body's `do` statements; for an Internal body the generated function name takes the place of `<endpoint>`. Internal bodies generate `on<Document><Event><n>` / `tick<Document><Seed><n>`, so the documents of one package never collide.
- A `do`'s arguments and outputs become its `tangine.Backing`, arguments in source order then the outputs in source order: a ctx reference `tangine.InSpec{Name: "name", Value: tangine.CtxRef{Path: []string{"key"}}}` (two steps: `[]string{"key", "sub"}`), a string `tangine.InSpec{Name: "name", Value: "text"}`, an integer `tangine.InSpec{Name: "name", Value: int64(403)}` (gen rejects one that does not fit `int64`), any other number `Value: float64(-1500)` (gen rejects one with no finite `float64`), `Value: true` / `Value: false`, `Value: nil` (`null`), a nested object or array `tangine.InSpec{Name: "name", Value: map[string]any{…}}` / `Value: []any{…}` — with strings as `string`, numbers as `int64(n)` / `float64(f)`, `true`/`false` as `bool`, `null` as `nil`, and each ctx reference inside (one or two steps) as `tangine.CtxRef{Path: …}`. Every ctx reference, top-level or nested, is resolved against the current ctx when the host function reads it with `tangine.Arg`/`OptArg`/`Backing.Get` — `nil` if missing (not an error). Each entry of the output block becomes one `tangine.OutSpec{Name: "out-name", Path: []string{"key"}}` (two steps: `[]string{"key", "sub"}`). A `do` with neither passes `nil`.
- **Callable functions — `Funcs` (R2).** TANGDOWN may call through an alias only functions the referenced package lists in its exported `var Funcs = tangine.Registry{…}`. When the Go package of the See path — the logical path resolved by the Go rule (§Logical paths) — can be located (via `go list` in the module of the document's directory), `tangdown gen` and `tangdown check md` read its source and report (only the Go implementation is checked; other languages' implementations are not): a package without `Funcs` (TGV-033); a called name not in `Funcs` (TGV-034); a kind mismatch (TGV-035; a `do` statement needs a do function; a case node that `uses` an aliased function and a `tangdown:Rules` entry `` `n` uses `alias`.`F` `` need a rule function); a `do` argument name or a rule `with {…}` name that is not an `in:` name of the Usage (TGV-036), or an output-block name that is not an `out:` name (TGV-037; a missing input is not reported — it may be read with `OptArg`). Only the top-level names of a block are checked — nested object keys are not. When the Usage's `in:` is the lone wildcard `"*": T` (a function taking any input names, e.g. tangstd `response`.`JSON`, whose whole argument object is the response body), argument names are not matched (the kind and output-name checks still apply). Types are not checked. A See path whose resolved Go package cannot be located (a typo, no module, no require, …), whose Go files do not parse, or whose `Funcs` is not a statically readable map literal is an error (TGV-040, once per alias, at its See line). An entry whose Usage cannot be read only skips that entry's name checks. A document without a path, or whose directory does not exist on disk (a program-built AST), has no module to locate packages from, so the Funcs check does not run. These errors print like every other diagnostic (`path:line:col: TGV-03N error: …`).
- `services/` endpoints are wrapped as HTTP handlers and `commands/` endpoints as Cobra subcommands, as before.

## Internal work (tangdown:Internal) — ticks / events (loop layer)

Work that self-triggers without an external request. **Repetition and infinity live here**. Translated into Go unexported funcs. **An Internal body holds only `do` statements**, in the same forms as an endpoint body (§Provides), and runs them top to bottom in order. It is written with numbered items (`1. `, `2. `, …) only; a `- ` item there is an error. `run`/`check` are removed and are an error here too (TGP-020) — a case is judged by naming it in a `do` condition.

```
- on <event>
  1. do `<func>` when `<case>`
- every <interval>
  1. do `<func>` once
- every <interval> until `<case>`
  1. do `<func>` once when `<case>`
```

| Syntax | Meaning |
|---|---|
| `on <event>` | Runs the body once upon receiving the event |
| `every <interval>` | Repeats the body at the interval (`30s`, `1hour`, `7:00` — see the note below) |
| `` every <interval> until `<case>` `` | Runs the body every tick until the termination condition is satisfied. **ctx is shared across ticks**. The termination condition uses the same case composition rule as §Node registration — terminates if one or more of `<case>`'s warrants prevail (verdict > 0) |

- One run of an Internal body (one tick, one event) is one execution in the sense of §Provides: a case is judged once, at its first reference in a condition, and the result is reused for the rest of that run (rule-function results are remembered by the engine until the next ctx write); a `do` that returns an error stops that run.
- AST: an Internal body's `do` statements are carried in `ast.Internal.Execs []ast.Exec` (source order).

```
- every 1s until `can serve coffee`
  1. do `arm`.`placeCup` once when `can place cup`
```

Event sources: referenced packages (`` `sensor`.`buttonPress` ``), completion of other work (`` `access`.complete ``), the system (`start`).

> **Implementation note (`every`'s time-of-day notation)**: a clock-of-day schedule such as `7:00` is valid at the language level, but the current reference implementation (codegen) supports **only positive duration intervals** — `time.ParseDuration` syntax (`30s`, `1h30m`) extended with `hour`/`minute`/`second` units (`1hour`, `5minutes`). A time-of-day schedule parses, `tangdown check md` warns about it (Lint), and `tangdown gen` rejects it with an error (it is not silently turned into a 24h interval) — a cron-style scheduler requires a separate implementation extension. An interval that does not have the shape of one — a clock time `H:MM`/`HH:MM`, or one ASCII token starting with a digit (`30s`, `1h30m`, `1hour`) — is a parser error (TGP-014, as KO `매 …마다`: `every 3 days` is an error, write `every 72h`); a token of that shape that is not a duration, or a duration of zero or less, is a `tangdown check md` error (TGV-012).

**Infinite state machine.** Each tick evaluates finite cases. Only the outer trigger repeats indefinitely.

### Tick idempotency requirement (MUST)

**Every `do` in an Internal body must be one of the following:**

- **(a) Idempotent** — the world is the same no matter how many times it executes (e.g., overwriting state, log-like recording)
- **(b) `once`** — guarded to once per ctx lifetime
- **(c) Protected by a counter/sensor guard reflecting completion state** — structured so that its condition case is no longer established once execution has finished in the resulting world

Rationale: a tick loop re-runs its body wholesale every tick. A `do` whose condition case is still established (or that has no condition) fires again every tick. In a coffee robot, (c) naturally holds — the condition for `pourWater` is `can pour water`, and pouring water causes the next step's sensor to update the world. But in domains where **the world does not reflect completion of execution**, such as transfers, filings, or dispatches, neither (a) nor (c) applies — you must use (b) `once` or design a completion counter.

> **Lint**: `tangdown check md` (`validate.Lint`) warns about every `do` in an Internal body that has no `once` guard (`internal line N: do F has no once guard and runs on every tangdown:Internal trigger`). The language has no marker for (a) idempotent or (c) completion-guarded actions, so such a warning on a deliberately idempotent `do` (e.g. a log write) is expected and is resolved by review, not by syntax.

### verdict → percent conversion

`% = (verdict + 1) × 50` — `+1.0` = 100%, `0.0` = 50%, `-1.0` = 0%. Used in the certainty gate (`if at least N% certain`), read from the condition case's verdict (the final claim verdict — §Go code generation). A `do` with `when` fires only when its case is established, so it always sees more than 50%.

## Example: robotic action control

```markdown
# Americano preparation

When a customer orders, place a cup, pour water, extract, and serve. The cases only
judge whether each step is possible; the endpoint moves the arm step by step on those judgments.

## tangdown:Subject
- this document is `americano` of `coffee`

## tangdown:See
- see `arm` from `robot/arm`
- see `sensor` from `robot/sensor`
- see `log` from `app/log`

## tangdown:Definitions
- `serve temperature` means 65°C as `sensor`.`Temperature`

## tangdown:Rules
- `order received` uses `sensor`.`isOrdered`
- `no cup` uses `sensor`.`noCupAvailable`
- `cup placed` uses `sensor`.`cupIsPlaced`
- `water poured` uses `sensor`.`waterIsPoured`
- `brewing complete` uses `sensor`.`isComplete`
- `low temperature` uses `sensor`.`temperatureLow` with `serve temperature`

## tangdown:Cases
- in case of `can place cup`
  1. `order received` is a general rule
  2. `no cup` is a counter rule
  3. don't `order received` when `no cup`

- in case of `can pour water`
  1. `cup placed` is a general rule

- in case of `can brew espresso`
  1. `water poured` is a general rule

- in case of `can serve coffee`
  1. `brewing complete` is a general rule
  2. `low temperature` is an except rule
  3. don't `brewing complete` when `low temperature`

## tangdown:Provides
- provides `make coffee`
  1. do `arm`.`placeCup` once when `can place cup`
  2. do `arm`.`pourWater` once when `can pour water`
  3. do `arm`.`extractShot` once when `can brew espresso`
  4. do `arm`.`serve` once when `can serve coffee`
  5. do `log`.`CoffeeStatus` when `can serve coffee`

## tangdown:Internal
- every 1s until `can serve coffee`
  1. do `arm`.`placeCup` once when `can place cup`
```

Read by an auditor: "To make coffee — if a cup can be placed, place a cup **once**; if water can be poured, pour it once; if espresso can be brewed, extract it once; if coffee can be served, serve it once and record the status. If there's no cup, the order reception is void. If the temperature is low, don't accept brewing as complete."

Each step's judgment sees the world changed by the steps before it — step 2's `can pour water` is judged after step 1 has placed the cup; `can serve coffee` is judged once in step 4 and reused in step 5. A step whose judgment is not established is skipped and the next step follows (it is not an error, so the endpoint does not stop). `log`.`CoffeeStatus` is log-like (idempotency requirement (a)), so it is left unguarded. The Internal trigger wakes every second until coffee can be served and places a cup once when it can — ctx is shared across ticks, so `once` keeps later ticks from placing another cup.

## Example: access control

```markdown
## tangdown:Subject
- this document is `access control` of `security`

## tangdown:See
- see `policy` from `bank/policy`
- see `log` from `app/log`

## tangdown:Definitions
- `blocklist` means ["203.0.113.7", "198.51.100.9"]

## tangdown:Rules
- `block ip` uses `policy`.`IsIPBlocked` with `blocklist`
- `exempt internal ip` uses `policy`.`IsInternalIP`

## tangdown:Cases
- in case of `can access`
  1. `user` is required
  2. `authenticate` is a general rule
  3. `block ip` is a counter rule
  4. `exempt internal ip` is an except rule
  5. don't `authenticate` when `block ip`
  6. don't `block ip` when `exempt internal ip`

## tangdown:Provides
- provides `access`
  1. `user` is required
  2. do `policy`.`Allow` when `can access`
  3. do `log`.`AccessResult` when `can access`
  4. do `policy`.`Deny` unless `can access`
```

Read by an auditor: "In case of can access — the user is required. If the IP is blocked, authentication is void. If the internal-IP exception holds, the block is void. To provide access — if access is possible, allow it and record the result. If access is not possible, deny it."

How the verdicts come out (every predicate here is bool, so each rule's own verdict is `+1` or `−1`):

| `block ip` | `exempt internal ip` | `block ip` verdict | `authenticate` verdict | `can access` | fires |
|---|---|---|---|---|---|
| false | — | −1 (does not apply) | +1 | established | Allow, AccessResult |
| true | false | +1 | 0 — one full rebuttal: `(1 − 1)/(1 + 1)` | not established | Deny |
| true | true | −1 — the exception gates its applicability to 0 | +1 — the gated rebuttal contributes 0 | established | Allow, AccessResult |

The exception does not attack `authenticate`; it removes `block ip` (a gate on the rebuttal), so the internal IP restores full authentication rather than a compromise value. To make blocking only partial, write `` `block ip` attacks `authenticate` with force 0.5 `` — then a blocked external IP leaves `authenticate` at `(1 − 0.5)/(1 + 0.5) ≈ 0.33`, which still prevails.

`` do `policy`.`Deny` unless `can access` `` is **an action taken on judgment rejection** — a negated condition + `do`. Rejection is one branch of the normal path. If `policy`.`Deny` returns an error, the endpoint stops there and returns that error.

## Example: bank transfer

```markdown
# Bank transfer

Withdraw, then deposit. If a withdrawal or deposit is not possible, reject.

## tangdown:Subject
- this document is `transfer` of `bank`

## tangdown:See
- see `bank` from `bank/core`
- see `log` from `app/log`
- see `error` from `tangstd/errors`

## tangdown:Rules
- `balance sufficient` uses `bank`.`hasBalance`
- `account frozen` uses `bank`.`isFrozen`
- `recipient valid` uses `bank`.`isValidAccount`

## tangdown:Cases
- in case of `can withdraw`
  1. `from account` is required
  2. `amount` is required
  3. `balance sufficient` is a general rule
  4. `account frozen` is a counter rule
  5. don't `balance sufficient` when `account frozen`

- in case of `can deposit`
  1. `to account` is required
  2. `recipient valid` is a general rule

## tangdown:Provides
- provides `transfer`
  1. `from account` is required
  2. `to account` is required
  3. `amount` is required
  4. do `error`.`Response` with {code: 409, message: "withdraw_denied"} unless `can withdraw`
  5. do `error`.`Response` with {code: 409, message: "deposit_denied"} unless `can deposit`
  6. do `bank`.`withdraw` once when `can withdraw`
  7. do `bank`.`deposit` once when `can deposit`
  8. do `log`.`TransferComplete` when `can deposit`
```

Read by an auditor: "To transfer — the from account, the to account and the amount are required. If a withdrawal is not possible, reject with withdraw_denied; if a deposit is not possible, reject with deposit_denied, and stop. Execute the withdrawal **once**, execute the deposit once, and record completion. If the account is frozen, the balance judgment is void."

If step 7's `deposit` returns an error, the endpoint stops there and returns that error — step 6's withdrawal has already executed. `undo`, which used to compensate this half-executed state, has been removed from Cases; how compensation is written in an endpoint is **decision pending**.

## Audit tooling — effect summary (MUST)

"What can this endpoint execute" is answered by the endpoint body alone: since Cases only judge, an endpoint's execution surface is exactly **its own `do` statements, in order**. A `do` cannot be added to a case (it is an error), so referencing a case via `checking` or a `do` condition can never silently widen an endpoint's execution surface. The same holds for an Internal trigger: its execution surface is its own `do` statements.

**Implementer requirement (MUST)**: `tangdown effects <subject>.<endpoint>` — prints the effect summary of the endpoint: its own `do` statements, in source order. `tangdown effects` also lists the `do` statements of Internal bodies.

- Each entry shows the function, `once`, and the condition (`when` or `unless` and the case name; nothing for an unconditional `do`).
- **Cases contribute nothing** — a case named in a condition, and `checking`, only judge and are pure.
- The effect summary of an endpoint without `do` statements (one that only declares `is required` inputs) is always the **empty set** — otherwise it is an implementation bug.

```
$ tangdown effects transfer.`transfer`
do   error.Response          (unless can withdraw)
do   error.Response          (unless can deposit)
do   bank.withdraw     once  (when can withdraw)
do   bank.deposit      once  (when can deposit)
do   log.TransferComplete    (when can deposit)
```

> **Recommendation**: automatically insert a per-endpoint effect table when rendering documents. When an auditor opens the document, "everything in the world this entry point can touch" should be visible in a single table. Using the diff of the effect summary as a review gate in CI is also recommended — so that expansion of the execution surface cannot pass through silently.

> **Implementation note (output alignment)**: the output example above is hand-aligned. The normative element is the **content and order of the 4 columns** (kind / func / once / condition), not character spacing — an implementation satisfies the spec by printing the same 4 columns with column-wise tab alignment (e.g., `text/tabwriter`). The exact rendering of the condition column is not fixed by this document (the previous case-attached form printed `(case / node)`).

## Parsing grammar

```
file = section*
section = subject_section | see_section | def_section | rules_section
        | cases_section | provides_section | internal_section | doc_section

def_stmt   = NAME "means" (JSON_STRING_ARRAY | literal ["as" FUNC_REF] | NEWLINE INDENT field_decl+)
           | NAME "reads" NAME "from" QUOTED_STRING
rules_stmt = NAME "uses" FUNC_REF [with_clause] [grounded_clause]   # "when" (the removed expression rule) is an error

cases_stmt = case_decl | required_decl | node_decl | edge_decl   # no execution statement in a case
case_decl  = "in" "case" "of" NAME                          # its body items are "N. " ordered items
node_decl  = NAME "is" ("a"|"an") ROLE_EXPR [using_clause | ["checking" CASE_REF] [with_clause] [grounded_clause]] [qual_clause] [level_clause]   # as KO, the with/grounded modifiers parse on any node; Validate judges them (TGV-022, TGV-007)
using_clause = "using" FUNC_REF [with_clause] [qual_clause] [grounded_clause]   # legacy migration input
level_clause = "," "level" ("fail" | "review")             # crisp reporting level
edge_decl  = DONT NAME "when" NAME                          # defeat edge, force omitted (1)
           | NAME "attacks" NAME "with" "force" WEIGHT      # defeat edge, explicit force
           | NAME "supports" NAME ["with" "force" WEIGHT]   # support edge, force omitted = 1
           | NAME "supersedes" NAME                         # supersede edge
           | "supersede" "in" "order" ":" NAME (">" NAME){2,} # desugared priority chain
with_clause = "with" (with_arg | do_args) [("and") (with_arg | do_args)]*   # at most one do_args block
grounded_clause = "grounded" "on" with_arg [("and") with_arg]*
qual_clause = "qualified" WEIGHT
WEIGHT     = DECIMAL                                       # value in [0, 1], at most 4 fractional digits
ROLE_EXPR  = "general" "rule" | "counter" "rule" | "except" "rule"
DONT       = "don't" | "do" "not"

provides_stmt = provides_decl
provides_decl = "provides" NAME NEWLINE INDENT provides_body+   # body items are "N. " ordered items, run top to bottom
provides_body = required_decl | do_stmt                    # run/check here is an error; required_decl checked at its position
required_decl = NAME "is" "required" ["as" TYPE_REF]
do_stmt    = "do" FUNC_REF ["once"] ["with" do_args] ["into" do_outs]
             ["when" CASE_REF [certainty_clause] | "unless" CASE_REF]   # a case of the same package, or `alias`.`case` of a See-declared TANGDOWN package; no condition = always fires
do_args    = "{" do_arg ("," do_arg)* "}"                  # level 1; top-level "{}" is an error
do_arg     = ARG_NAME ":" (scalar | obj2 | arr2)
scalar     = CTX_REF | JSON_STRING | JSON_NUMBER | "true" | "false" | "null"   # JSON literals per RFC 8259
obj2       = "{" [ARG_NAME ":" scalar ("," ARG_NAME ":" scalar)*] "}"   # level 2 object: scalars only
arr2       = "[" [elem2 ("," elem2)*] "]"                # level 2 array
elem2      = scalar | obj3
obj3       = "{" [ARG_NAME ":" scalar ("," ARG_NAME ":" scalar)*] "}"   # level 3: only as an arr2 element
do_outs    = "{" do_out ("," do_out)* "}"                 # one or more; "{}" is an error
do_out     = ARG_NAME ":" CTX_REF                         # no repeated name, no repeated path
CTX_REF    = "ctx[" QUOTED_STRING "]" ["[" QUOTED_STRING "]"]   # one or two levels, non-empty keys
certainty_clause = "if" THRESHOLD_OP INT "%" "certain"     # INT in 0..100; not with "unless"

internal_stmt = on_decl | every_decl
on_decl    = "on" EVENT NEWLINE INDENT internal_body+      # body items are "N. " ordered items
every_decl = "every" INTERVAL ["until" NAME] NEWLINE INDENT internal_body+   # INTERVAL = H:MM | HH:MM | one ASCII token starting with a digit
internal_body = do_stmt                                    # run/check here is an error

THRESHOLD_OP = "at" "least" | "above" | "less" "than" | "at" "most"
NAME = BACKTICK_STRING
FUNC_REF = NAME | NAME "." NAME
CASE_REF = NAME | NAME "." NAME        # same grammar as FUNC_REF: bare local case, or `alias`.`case`
```

- A `do`, `run … when`, or `undo` item inside a case is an error (TGP-020). A `run` or `check` item inside an endpoint or Internal body is an error (they are removed, TGP-020). `undo` is recognized as a keyword but rejected in a case, an endpoint and an Internal body (decision pending — §undo).
- Use bullets for optional case properties before the numbered body. Number case rules and edges, endpoint steps and internal steps consecutively from 1.
- An item that matches no form of its section gets its code by the same rule as in the KO edition (DIAGNOSTICS.ko.md): when the item cut at a word boundary is a complete statement and the rest does not open a clause (it starts with no comma, name, block or keyword), the rest is text left over, TGP-015; otherwise, when a keyword of the section's forms is a bare word anywhere in the item, the form is broken, TGP-014 (a misplaced keyword — the EN counterpart of a misplaced KO particle —, leading text and a broken clause included); otherwise it is no statement of the section, TGP-013. A number out of range in a number slot is TGP-016; a `{…}` block without its `with`/`into`, or left unclosed, is TGP-019.
- A ctx reference is `ctx[…]` only; the KO spelling `맥락[…]` is not accepted in an EN document (and `ctx[…]` not in a KO one).
- Keywords: `this`, `document`, `see`, `means`, **`reads`**, `as`, `is`, `a`, `an`, `from`, `general`, `rule`, `counter`, `except`, `case`, `using`, **`uses`**, `checking`, `with`, `qualified`, **`attacks`**, **`supports`**, **`force`**, `provides`, `required`, `run`, `check` (both removed — rejected), `do`, `don't`, `not`, `when`, **`unless`**, **`once`**, **`undo`** (rejected — decision pending), `into`, **`supersedes`**, **`level`**, **`fail`**, **`review`**, **`grounded`**, `on`, `every`, `until`, `has`, `if`, `at`, `least`, `above`, `less`, `than`, `most`, `certain`, `and`, `in`, `of`, `order`, `supersede`.

## Go API correspondence table

| TANGEUL | Go |
|---|---|
| `` this document is `d` of `p` `` | `package p` (the generated file of document `d`) |
| `` see `p` from `path` `` | `import p "…"` — the logical path `path` resolved by the Go rule of §References: `tangdown/<pkg>` → `import p "github.com/tangine/tangcore/go/pkg/<pkg>"`, `tangstd/<pkg>` → `import p "github.com/tangine/<standard module>/go/pkg/<pkg>"`, any other `a/b` → `import p "<module root>/a/b"`. A TANGDOWN package reference imports the path the registry derives from its directory |
| `` `x` means ["a", "b"] `` | `tangine.NewStringListSpec("x", []string{"a", "b"})` |
| `` `x` reads `loader` from "./x.json" `` | loader snapshot at compile/generate time, then the same `NewStringListSpec` |
| `` in case of `x` `` | `x := tangine.NewGraph("subject.x")` |
| `` `x` is a general rule using fn `` | `x := g.Rule(fn)` |
| `` `x` is a counter rule using fn `` | `x := g.Counter(fn)` |
| `` `x` is an except rule using fn `` | `x := g.Except(fn)` |
| `` `x` is a general rule checking `y` `` | `x := g.Rule(checkCase(y))` — **`y` is Evaluate (pure)**; an Evaluate error is re-raised, never folded into `−1` |
| `` `x` is a general rule checking `alias`.`y` `` | `x := g.Rule(alias.CheckingY)` — cross-package call; `alias` resolves to the Go import path the registry derives from the referenced package directory, and `CheckingY` is the exported wrapper the referenced document emits for case `y` (Evaluate, pure) |
| `` `n` uses `p`.`fn` with `x` grounded on `body` `` | host predicate declaration; `x` is injected as a Spec and `body` is the ground contract |
| `` with `term` `` / `qualified 0.8` | `.With(defs["term"])` / `.Qualifier(0.8)` |
| `` `n` uses `p`.`fn` with {a: ctx["k"], b: "x"} `` (rule arguments) | `.With(tangine.InSpec{Name: "a", Value: tangine.CtxRef{Path: []string{"k"}}}, tangine.InSpec{Name: "b", Value: "x"})` — one `InSpec` per entry, same value encoding as `do` arguments |
| `` grounded on `source-body` `` | `.Grounds("source-body")` |
| `` don't `x` when `y` `` | `y.Attacks(x)` |
| `` `y` attacks `x` with force 0.5 `` | `y.Attacks(x, 0.5)` (explicit force; `with force 1` → `y.Attacks(x, 1)`) |
| `` `y` supports `x` `` / `` `y` supports `x` with force 0.5 `` | `y.Supports(x)` / `y.Supports(x, 0.5)` |
| `` `x` supersedes `y` `` | `x.Supersedes(y)` |
| `` supersede in order: `A` > `B` > `C` `` | `A.Supersedes(B)`, `A.Supersedes(C)`, `B.Supersedes(C)` |
| `` , level fail `` / `` , level review `` | `.Level(tangine.Fail)` / `.Level(tangine.Review)` |
| `` in case of `x` `` (the case as a whole) | one rule func `CheckingX(tangine.Context, tangine.Backing) (float64, any)` — the claim verdict and evidence |
| `` provides `x` `` | one do func `func(tangine.Context, tangine.Backing) error` that runs the body in order and returns the first error |
| `` do `fn` `` / `` do `fn` when `c` `` / `` do `fn` unless `c` `` | call `fn` (host signature `func fn(tangine.Context, tangine.Backing) error`) — always / if `c`'s verdict `> 0` / if `c`'s verdict `≤ 0`; `c` is judged once per execution and reused. `with {…}` entries become `tangine.InSpec`s (nested values as `map[string]any`/`[]any`; every ctx reference as `tangine.CtxRef`, resolved when the host function reads it) and each `into {…}` entry one `tangine.OutSpec` of its Specs |
| `` `p`.`fn` `` (a host function reached through a See alias, in `uses`/`do`) | `p.Fn` — the first letter is upper-cased so the Go symbol is exported (`` `bank`.`withdraw` `` → `bank.Withdraw`); a bare same-package name, a name that already starts upper-case, or one that starts with Hangul is kept as written |
| `` do `fn` when `c` if at least 75% certain `` | gated on the verdict of case `c` (`>= 0.5`) |
| **`` do `fn` once when `c` ``** | **ctx guard `once:<subject>.<endpoint>#<n>` — consumed after a successful fire** |
| `` undo `fn` when `n` `` | not accepted — error in a case, an endpoint and an Internal body (**decision pending**) |
| `` run `c` when `n` `` (in a case) | not accepted — error (Cases only judge) |
| `` provides `x` `` / `` on … `` + `` run `c` `` / `` check `c` `` | not accepted — error (a body judges a case only by naming it in a `do` condition) |
| `` `f` is required `` | `ctx.Get("f")` + nil check at its position, `tangdown.ErrRequired` on failure |
| `on event` | event handler registration |
| `every 30s` | `time.NewTicker` + goroutine, runs the body's `do` statements every tick — ctx shared across ticks |
| `` every 30s until `c` `` | ticker + Evaluate `c` every tick, terminates on pass |

## Design principles

1. **Markdown is the code itself** — documentation and policy in one file. GitHub renders it, the parser executes it.
2. **Strict section structure** — each statement type belongs only to its designated section.
3. **Separation of judgment and execution by section** — Cases only judge; an endpoint or Internal body executes its `do` statements in order, each conditioned on a case or unconditional. Cases are never called explicitly — naming a case in a `do` condition is the judgment, made once per execution and reused. Judgment is pure wherever it is used (`checking`, a `do` condition, `until`).
4. **Three-way split of declaration, connection, and execution** — node registration (`is a ... rule`) and defeat edges (`don't ... when`) live in Cases; execution (`do`, `do … when`, `do … unless`) lives in Provides and Internal bodies, triggered by a case being established or not, or unconditionally.
5. **Policy in Cases, sequence in Provides** — Cases hold the judgment policy; Provides holds the provision surface (CLI/HTTP/func), required inputs, and the ordered steps the endpoint executes.
6. **Separate execution from evaluation.** Each tick may evaluate a case with bounded internal feedback.
7. **Continuous-valued verdict** — a counter rule lowers its target through both numerator and denominator (one full rebuttal → 0), an except rule gates its applicability (one full exception → −1), and an attack force scales either. Graded execution via the certainty gate (`if N% certain`).
8. **No concealment** — all policy is open to the auditor.
9. **1:1 Go API correspondence** — `checking→Evaluate`, `once→ctx guard`; one case = one rule func, one endpoint = one do func.
10. **Written by AI, read by humans** — readability is maximized.
11. **Repetition is only safe on top of idempotency** — every `do` in an Internal body is either idempotent, `once`, or protected by a completion guard. The tick loop runs only on top of this contract.
12. **Failure is never silent** — a `do` that returns an error (or fails) stops the execution, which returns that error. How a half-executed endpoint is compensated (`undo`) is decision pending.
13. **The execution surface must be statically enumerable** — an endpoint's effect summary is its own `do` statements, listed without executing anything. Execution order is the endpoint body's numbered order — same document, same world, same sequence.

## Judgment records

After a successful case evaluation, `judgments["ready"]` reads the record at
`ctx["judgments"]["ready"]`. Its `["verdict"]` is the final claim verdict. Its `["results"]` contains the claim record with evidence and optional trace.
Reading does not trigger evaluation. The last successful evaluation of the
same name replaces its record. Each iteration records its own judgments locally.
The reserved root `judgments` cannot be an output target or iteration variable.

## System phases (Go)

Declare systems after Cases and before Provides. The original flat list of judgments and stop conditions remains valid. This example assumes local cases and host functions.

```markdown
## tangdown:Systems

- System `drive` runs for at most 100 ticks
  - Observe
    1. do `sense`
  - Judge
    1. judge `advance`
  - Act
    1. do `move` when `advance`
    2. do `halt` unless `advance`
  - Stop
    1. stop if `arrivalConfirmed`

## tangdown:Provides

- provides `start`
  1. execute system `drive`
```

Observe and Act are optional. Judge and Stop each occur once and require distinct cases. Do not mix grouped and flat syntax.

1. **Observe** reads prior verdicts, defaulting to zero for missing records.
2. **Judge** evaluates participants against the updated context and the previous tick's verdicts. Cases in this phase do not see each other's new results. Rebuttal cycles inside a case are solved within this evaluation and do not count as ticks.
3. **Act** runs matching calls in order using this tick’s participant verdicts.
4. **Stop** evaluates termination cases against current verdicts and action outputs. Verdicts of other stop cases are those of the previous tick. Any positive stop verdict terminates the system. The final allowed tick also runs Stop. The caller is responsible for safe shutdown on errors or exhaustion.

Observe and Act accept numbered do statements with the usual arguments, outputs and once guards. Conditions can only name Judge participants. They read a snapshot at phase entry without reevaluation. Errors skip later phases. A failed tick publishes no new judgments. External effects and ordinary context writes are not rolled back. Systems support Markdown to Go generation only. GEUL encoding is unavailable.
