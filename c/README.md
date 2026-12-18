# tango (C) — `gen`, `check custom`

[한국어](README.ko.md)

A C port of Go's `tango check custom`, version 0.10.0, MIT license (see
`../LICENSE`). It checks that C host functions (rule and do) are written
to the toulmin/c function contract. It has two uses: checking tangostd/c,
and checking your own custom functions.

It only reads source. It never preprocesses, builds or runs the checked
code. libclang is not used: the parser is a small hand-written C reader
(comments, strings, `#include` lines and brackets, then top-level
declarations and function definitions), enough for the shapes below.

## Generate C

Run `build/tango gen PATH -t c -o OUT`. The target defaults to C. PATH is a Markdown document or a directory of sibling `*.tango.md` documents. OUT is a directory for `tango_gen.c` or an explicit `.c` path. Omit OUT for stdout. The compiler runs entirely in C. Link the generated unit against the referenced tangostd packages and toulmin. See `tests/gen/run.c` for the calling convention.

- `tango_checking(name, ctx, host, &verdict)` calculates the maximum active warrant verdict or −1. Composition preserves graded verdicts, including All and Any.
- `tango_provide(name, ctx, host)` runs ordered actions. Nested each steps have per-item local writes and a fresh judgment cache. A successful once action records its position on the root context.
- `tango_internal(kind, name, ctx, host, &done)` handles one event (`on`) or tick (`every`). The host schedules ticks. The until case is evaluated before the body and sets done when it prevails.
- Use a map context owning `toulmin_value` pointers. Host functions are entries of a `toulmin_registry`. A qualified custom function uses the name `alias.function`. To supply user_data, set a pointer value whose tag and key match, for example `ctx->set(ctx, "tangostd/mail", toulmin_value_ptr("tangostd/mail", &transport, NULL))`. For custom functions use `host/function`. Host evidence must be a transferred `toulmin_value`. Release a returned error with `toulmin_error_free`.

After successful case evaluation, read `judgments["case"]` in an argument block. Its `["verdict"]` and `["results"]` fields also accept dot notation. The canonical path is `ctx["judgments"]["case"]`. These paths are read-only. Reads use the latest record and never trigger reevaluation. Each iteration has its own writes.

The compiler supports the ordinary Korean and English rule, case and action forms with named input/output blocks. Definitions support inline JSON string lists, JSON list files loaded relative to their document at generation time and named list criteria combined with argument blocks. It rejects unsupported forms including constructor-backed definitions, level/grounds metadata, typed requirements and cross-package case references. Host functions resolve at execution. Each compiled package exports the same entry points and should be linked separately.

## Install

```sh
make            # builds build/tango; toulmin/c is taken from ../../toulmin/c
make test       # builds and runs build/test_tango (run from this folder)
```

It needs a C11 compiler and toulmin/c (`libtoulmin.a`, built by `make`
when missing). Another toulmin/c can be given with `make TOULMIN=path`.

## Usage

```sh
build/tango check custom [PATH]   # PATH defaults to "."
```

PATH is a folder. Each folder under it that holds `.c` files is one
package: its `.c` and `.h` files. The checker skips `test_*.c` and
`test_*.h` files, `testdata` folders, `.md` files and hidden entries.

Each diagnostic is printed as one line on stdout. The lines are sorted by
file, line, column, code and message, and a count line comes last:

```
file:line:col: CODE [level]: message
check N, lint M
```

Lines and columns start at 1, and columns count bytes. A file that cannot
be read is reported at `0:0`. The exit codes are the same as Go's:

| Exit | When |
|---|---|
| 0 | No check diagnostics. Lint-only output still exits 0. |
| 1 | Check diagnostics, or PATH is missing or not a folder. stderr says `PATH: N check diagnostics`, `PATH: not a folder`, or `stat PATH: …`. |
| 2 | Usage mistake: more than one PATH, an unknown flag, or an unknown command. stderr shows `Error: …` and the usage. |
| 3 | Internal error (a tango bug, or out of memory). |

### std or custom

There is no flag for this. The nearest folder at or above PATH that holds
a pkg-config template (`*.pc.in`) decides. If its `Name:` is `tangostd`
(tangostd/c's `tangostd.pc.in`), the code is **std**. In every other case,
including no template at all, the code is **custom**.

In std code a package's public header `include/tangostd/<package>.h`
(next to the template) belongs to that package, and `<tangostd/X.h>` and
`"../X/…"` name package X of the same run.

## Rules

Every code comes from `../go/pkg/custom/codes.yaml`, the single source of
codes. `tests/test_tango.c` checks that every code reported here is a live
code there, that the live codes are exactly the reported ones and the ones
listed as not reported, and that each reported code has a test case.

| Code | Level | What it checks in C | Target |
|---|---|---|---|
| TSP-001 | check | A folder or a `.c`/`.h` file cannot be read. The rest is still read. | both |
| TSP-002 | check | A file cannot be read as C tokens: an unclosed comment, string or character literal, or brackets `()[]{}` that do not match. That file adds nothing else. | both |
| TSV-006 | check | A function or variable is defined twice in one package: twice in one file, or non-`static` in two files. A second non-`static` `toulmin_registry` in the package is also reported. | both |
| TSV-007 | check | The package's `toulmin_registry` cannot be read statically. It must be `{entries, sizeof entries / sizeof entries[0]}` (or `{NULL, 0}`) over a `toulmin_func_entry` array with an initializer in the same file, and every entry must be `{"Name", rule, do_fn, "usage"}` (designated fields allowed) with a string-literal name and usage. An entry whose name cannot be read is reported and skipped by TSV-008/009. | both |
| TSV-008 | check | An entry is not a rule or do function of its own package: neither or both of `rule` and `do_fn` set; a slot that is not a function name; a name that is not the snake_case of the entry name or does not end in `_` plus it (`"IsPaid"` → `is_paid`, `tangostd_approve_is_paid`); a function not defined in the package; a `static` function; a do in `rule` or a rule in `do_fn`; the old bool rule (`bool *out_activated`); any other signature. | both |
| TSV-009 | check | The usage is rejected by toulmin/c `toulmin_parse_usage`. A rule with `out:` is also reported. | both |
| TSV-010 | check | A non-`static` function with a rule or do signature is not registered in its package's `toulmin_registry`. | both |
| TSV-011 | check | Custom code does I/O: it includes a database, Redis, network (sockets, `netdb.h`, libcurl, gRPC, AWS), process (`spawn.h`, `sys/wait.h`) or file-walking header (`dirent.h`, `ftw.h`, `fts.h`, `glob.h`, …), or calls a file function (`fopen`, `open`, `stat`, `mkdir`, `unlink`, `rename`, …) or a process function (`system`, `popen`, `fork`, `exec*`, `posix_spawn*`) in a function body. | custom |
| TSV-012 | check | tangostd code includes a SQL client header (the list of tangostd/c `tests/nodb/test_nodb.c`: `libpq-fe.h`, `sqlite3.h`, `mysql.h`, `sql.h`, `sqlext.h`, and `libpq/`, `postgresql/`, `mysql/`, `mariadb/`). Including a package of the same run that reaches one of them is also reported, with the include chain in the message. | std |
| TSV-013 | check | A tangostd `interface.yaml` declares a database contract. It uses the same signs as Go: `query:` ports, `canonical_ddl`/`canonical_queries`, DDL, SQL statements and `postgres`. | std |

A rule is `toulmin_status f(toulmin_context *, toulmin_spec *const *,
size_t, void *, double *out_verdict, void **out_evidence)` and a do is
`toulmin_error *f(toulmin_context *, toulmin_spec *const *, size_t,
void *)`, the `toulmin_verdict_func` and `toulmin_do_func` of
`toulmin/toulmin.h`. Parameter names are free.

These codes are not reported:

| Code | Why |
|---|---|
| TSP-003, TSP-004, TSV-002 | The specs folder layout is not part of this port. |
| TSP-005 | Nothing in C ignores a `_` name the way Go does. |
| TSP-006 | C has no import path, so a folder name is never invalid. |
| TSV-001 | C has no package clause. |
| TSV-003 | C has no `package main`. |
| TSV-004, TSV-005 | Retired in codes.yaml. |

## Differences from Go

- The parser is a hand-written reader, not a compiler front end. It does
  not run the preprocessor: every `#if` branch is read, and macros are not
  expanded, so a function written through a macro is not seen.
- A package is a folder with `.c` files, and the registry is the
  package's non-`static` `toulmin_registry` (Go: `var Funcs`).
- TSP-002 reports token and bracket errors only, one per file.
- TSV-006 compares functions and variables, not types or macros.
- TSV-011 has no generated-file exemption, since C has no standard
  "generated" marker.
- std or custom is decided by `*.pc.in` instead of `go.mod`.

## Case properties

Case properties precede numbered rules and edges. Use each bullet at most once, in any order. Cycles default to disabled. Alpha and exponent are independent positive decimals with default 1. Every attack path must lead to the same general claim. Cyclic groups must have an exit and may not contain exceptions.

- `- Cycles are allowed.`
- `- Alpha is 1.5.`
- `- Exponent is 2.`

Before the numbered case steps, use `- Alpha is ctx["tune"]["alpha"].` or `- Exponent is ctx["power"].`. Each property accepts one constant or context reference and defaults to 1 when omitted. To use a prior verdict, map it to a positive finite number in the workflow and store it in context. Each evaluation reads the values once and holds them fixed through all cycles. Missing or invalid referenced values fail evaluation.
