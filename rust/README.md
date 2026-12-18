# tango (Rust) — `gen`, `check custom`

[한국어](README.ko.md)

The CLI generates Rust from TANGEUL and checks Rust host functions. It checks that Rust host
functions (rule and do) follow the toulmin/rust function contract. It has
two uses: checking tangostd/rust, and checking your own custom functions.

It only reads source, using [syn](https://docs.rs/syn). It never builds,
runs or imports the checked code.

## Rust generation

```sh
tango gen ./rules -t rust -o rules.rs
tango gen example.tango.md > example.rs
```

The generator reads one English or Korean TANGEUL document or the `*.tango.md`
files directly under a directory. A directory produces one Rust module for
one package. The Rust CLI defaults to `-t rust`. When `-o` names an existing
directory the module uses the input stem or `tango.rs` for package input.

The generated module requires `toulmin` and, for standard calls, `tangostd`.
Include it with `mod rules;`. Pass a `toulmin::Registry` for host functions,
keyed by the written name or `alias.name`. An empty registry suffices for
standard functions. At generation time the CLI reads the adjacent
`tangostd/rust/src` registries when present to check function names, kinds and
argument names. At execution time it checks registry lookups and propagates
evaluation and action errors.

```rust
let ctx = toulmin::MapContext::new();
let hosts = toulmin::Registry::default();
let (verdict, evidence) = rules::evaluate("gate", &ctx, &hosts)?;
rules::execute("inspect", &ctx, &hosts)?;
```

Cases support rule composition, attacks, supersession, qualifiers, and
`for all` / `for any`. Endpoints support required inputs, `when`, `unless`,
certainty gates, `once`, input/output blocks, and nested `for each`. A case
condition is evaluated once per execution scope. Each item has local writes
and reads through to its parent. Successful once guards persist in the root context
by nested position, from the innermost index to the outermost one. Required inputs
in cases are documentation. Endpoints enforce them when the step is reached. Use `Vec<Rc<dyn Any>>` for mixed items and
`HashMap<String, Rc<dyn Any>>` for records. Primitive vectors also work.

A successful case evaluation stores its latest judgment by case name.
A rule or action can read `judgments["gate"]` for the record,
`judgments["gate"]["verdict"]` for the single claim verdict
or `judgments["gate"]["results"]` for the single claim snapshot in `Vec<toulmin::EvalResult>`.
The equivalent long form starts with `ctx["judgments"]`. These references
read existing results without triggering an evaluation. The path is read-only.
Each loop iteration has its own judgment scope.

For Internal, `INTERNAL` lists (document, event or interval text, optional
period) in source order. The host delivers one event or tick by calling
`internal(index, &ctx, &hosts)`. Retain the context across ticks for `once`.
A true result means `until` is satisfied and the timer can stop. Errors
propagate to the host. The host schedules ticks and chooses whether to retry.
Loops are only valid under Provides.

This version rejects cross-package case calls, ground contracts, reporting
levels, typed requirements, clock-of-day schedules and definitions beyond
literal string lists. The CLI emits Rust directly and checks its syntax
with syn. Compile generated modules in the host crate to check Rust types.

## Install

```sh
cargo install --path rust   # from the tango repository; toulmin is taken from ../../toulmin/rust
```

You can also run it without installing: `cargo run -- check custom [PATH]`
in this folder. It needs a Rust toolchain with `LazyLock` (1.80 or later)
and the toulmin repository next to tango.

## Usage

```sh
tango check custom [PATH]   # PATH defaults to "."
```

PATH is a folder. The checker reads it like this:

- Inside a crate, that is, a folder whose `Cargo.toml` has a `[package]`
  name, only `src/` is read. `target`, `tests`, `benches`, `examples` and
  `src/bin` are skipped, as are hidden entries.
- Each module folder is one package, as in toulmin's `Registry::check`.
  The package holds the folder's `.rs` files, and its `mod.rs`, `lib.rs` or
  `main.rs` registers `FUNCS`. Its path is `crate::mod::...`.
- A folder outside any crate is read as a loose package named by its
  relative path.
- `tests.rs`, `*_test.rs` and items under `#[test]` or `#[cfg(test)]` are
  left out.

Each diagnostic is printed as one line on stdout. The lines are sorted by
file, line, column and code, and a count line comes last:

```
file:line:col: CODE [level]: message
check N, lint M
```

Lines and columns start at 1, and columns count bytes. A diagnostic about a
whole file or folder is printed at `0:0`. The exit codes are the same as
Go's:

| Exit | When |
|---|---|
| 0 | No check diagnostics. Lint-only output still exits 0. |
| 1 | Check diagnostics, or PATH is missing or not a folder. stderr says `PATH: N check diagnostics`, `PATH: not a folder` or `PATH: <error>`. |
| 2 | Usage mistake: more than one PATH, an unknown flag or an unknown command. stderr shows `Error: …` and the usage. |
| 3 | Internal error (a tango bug). |

### std or custom

There is no flag for this. The nearest `Cargo.toml` at or above PATH that
has a `[package]` name decides. If the name is `tangostd`, the code is
**std**. In every other case, including a missing manifest, the code is
**custom**.

## Rules

Every code comes from `../go/pkg/custom/codes.yaml`, the single source of
codes. The unit tests in `src/codes.rs` read that file and check that each
code reported here is a live code there with the same Go name.

| Code | Level | What it checks in Rust | Target |
|---|---|---|---|
| TSP-001 | check | A folder or `.rs` file cannot be read. The rest is still read. | both |
| TSP-002 | check | syn rejects a `.rs` file. The error is reported at its span, and the file is then left out. | both |
| TSP-006 | check | A folder below `src/` is not a Rust module name (an ASCII identifier, not `_`), such as `my-pay`. Its files are not read. | both |
| TSV-003 | check | The crate is a binary crate (`src/main.rs` without `src/lib.rs`). It cannot be imported, so its host functions can never be called. Reported at `fn main`. | both |
| TSV-006 | check | A public function, or `FUNCS`, is declared twice in one module folder. Reported at the later declaration. | both |
| TSV-007 | check | `FUNCS` cannot be read statically. It must be `pub static FUNCS: LazyLock<Registry> = LazyLock::new(\|\| Registry(BTreeMap::from([...])))` (or `BTreeMap::new()`), each element `("Key", FuncEntry { func: Func::Rule(name) or Func::Do(name), usage: "..." })` with a string-literal key and usage. If `FUNCS` or a key cannot be read, TSV-010 is not reported for that folder. | both |
| TSV-008 | check | A `FUNCS` entry is not a rule or do function of its own folder: no `func`; a `func` that is not `Func::Rule(name)`/`Func::Do(name)`; a key that is not PascalCase or whose snake_case is not the function name (`"IsPaid"` → `is_paid`); a function not declared in the folder; a function that is not `pub`; generics, `const`, `async`, `unsafe` or `extern`; the wrong signature; a `Func::Rule` on a do function or the reverse. The deprecated value form `-> Result<Option<Rc<dyn Any>>, Box<dyn Error>>` has its own message. | both |
| TSV-009 | check | The usage is rejected by `toulmin::parse_usage`, or a rule has `out:`. | both |
| TSV-010 | check | A `pub fn` with a rule or do signature is not registered in its folder's `FUNCS`. | both |
| TSV-011 | check | Custom code names an I/O path, in `use`, `extern crate`, a path in code or a path inside a macro: `std::fs`, the sockets of `std::net`, `std::os::unix::{fs,net}`, `std::process::{Command,Child,Stdio}`, the `fs`/`net`/`process` modules of tokio and async-std, HTTP, gRPC, mail, Redis and S3 clients (`reqwest`, `ureq`, `hyper`, `tonic`, `lettre`, `redis`, `s3`, `aws_sdk_*`, …) and the database crates. The first use of each path per file is reported. | custom |
| TSV-012 | check | tangostd reaches a database crate (the list in tangostd/rust `tests/no_db.rs`: `sqlx`, `postgres`, `tokio-postgres`, `diesel`, `rusqlite`, …). This covers a `[dependencies]` entry of `Cargo.toml` (dev-dependencies are allowed), a path naming the crate, and a path to another module of the run that reaches one, with the chain in the message. | std |
| TSV-013 | check | A tangostd `interface.yaml` declares a database contract. It uses the same signs as Go: `query:` ports, `canonical_ddl`/`canonical_queries`, DDL, SQL statements and `postgres`. | std |

A rule is `fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>>`.
The older `(bool, …)` result still works. A do is
`fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>`. Types
may be written with their `std::`, `core::`, `alloc::` or `toulmin::`
paths. Parameter names are free.

## Differences from Go

- **Codes not reported.** TSP-005 is not reported because cargo does not
  skip `_` names. TSV-001 is not reported because Rust has no package
  clause. TSP-003, TSP-004 and TSV-002 are about yongol and only apply to
  Go. TSV-004 and TSV-005 are retired.
- **Package unit.** A Go package is a folder, and so is a Rust module
  folder here. A file module (`src/pay.rs`) belongs to the folder it
  lies in.
- **Binary crates (TSV-003).** In Go, `package main` cannot be imported.
  The Rust equivalent is a crate with `src/main.rs` and no `src/lib.rs`.
- **I/O (TSV-011).** Go looks at import paths and calls of os file
  functions. Rust has no import list, so every path the code names is
  checked after `use` aliases are expanded. Go bans `net/http`, `net/rpc`
  and `net/smtp`. In Rust the raw sockets of `std::net` are banned, while
  its address types (`IpAddr` and the like) stay allowed. The yongl
  generated-file exemption does not apply, because yongl import writes
  Go only.
- **Database imports (TSV-012).** Go reports only imports in code. Rust
  also reports a database crate listed under `[dependencies]` in
  `Cargo.toml`, as tangostd/rust `tests/no_db.rs` does, at its line.
- **No type information.** Like Go's checker without go/types, names are
  matched by their written paths. A `use toulmin as t` alias for the
  toulmin types is not followed.

### Case properties

Before numbered statements, use `- Cycles are allowed.`, `- Alpha is 1.5.` and `- Exponent is 2.` at most once each in any order. Cases default to acyclic evaluation with alpha and exponent 1. Both accept finite positive decimals independently of cycle permission. Only rebuttal cycles reaching a single general claim are allowed.

Before the numbered case steps, use `- Alpha is ctx["tune"]["alpha"].` or `- Exponent is ctx["power"].`. Each property accepts one constant or context reference and defaults to 1 when omitted. To use a prior verdict, map it to a positive finite number in the workflow and store it in context. Each evaluation reads the values once and holds them fixed through all cycles. Missing or invalid referenced values fail evaluation.
