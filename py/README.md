# tango (Python) — `gen`, `check custom`

## Native Python generation

```sh
python -m tango gen ./policies -t py -o ./generated
```

One directory of English and Korean Markdown files generates one `<package>_tango.py`. A Python file is also accepted as the output. Install tangostd/py for standard registry references. The generator runs without Go.

Instantiate `Program(host)` with a dictionary mapping local names or external `path.name` references to Python callables. Use `checking_case_name(ctx)` for a verdict and evidence, and `endpoint_name(ctx)` for ordered actions. Spaces in names become underscores.

Quantified checking handles all and any. Nested each blocks are confined to Provides. Each item has local bindings and cached conditions. Once guards persist by position. Call `on_event` for event bodies. Each `tick_N` method runs a blocking periodic loop with an optional pre-tick until check. Exceptions propagate to the caller.

The input is Markdown. GEUL input and reporting levels are unavailable. External host functions, referenced case wrappers and typed constructors are supplied by the caller.

## Host checks

A Python port of Go's `tango check custom`. It checks that Python host
functions (rule and do) are written to the toulmin/py function contract.
It has two uses: checking tangostd/py, and checking your own custom
functions.

It only reads source with the standard `ast` module. It never imports,
builds or runs the checked code.

## Install

```sh
pip install ./py   # from the tango repository; toulmin is taken from ../../toulmin/py
```

Without installing, run it from this folder with `PYTHONPATH=src:../../toulmin/py/src`.
It needs Python 3.11 or later (for `tomllib`), toulmin/py and PyYAML.

## Usage

```sh
python -m tango check custom [PATH]   # PATH defaults to "."
```

PATH is a folder. Each folder under it that holds `.py` files is one
package. Inside a package the checker skips `test_*.py` and `conftest.py`,
just as toulmin's `Registry.check` does. It also skips hidden entries
and `__pycache__`.

Each diagnostic is printed as one line on stdout. The lines are sorted by
file, line, column, code and message, and a count line comes last:

```
file:line:col: CODE [level]: message
check N, lint M
```

Lines and columns start at 1, and columns count bytes. The exit codes are
the same as Go's:

| Exit | When |
|---|---|
| 0 | No check diagnostics. Lint-only output still exits 0. |
| 1 | Check diagnostics, or PATH is missing or not a folder. stderr says `PATH: N check diagnostics`, `PATH: not a folder`, or `stat PATH: …`. |
| 2 | Usage mistake: more than one PATH, an unknown flag, or an unknown command. stderr shows `Error: …` and the usage. |
| 3 | Internal error (a tango bug). |

### std or custom

There is no flag for this. The nearest `pyproject.toml` at or above PATH
decides. If its `[project] name`, normalized as in PEP 503, is `tangostd`,
the code is **std**. In every other case, including a missing or
unreadable manifest, the code is **custom**.

## Rules

Every code comes from `../go/pkg/custom/codes.yaml`, which is the single
source of codes. `tests/test_codes.py` checks that each code reported here
is a live code there and has the same name.

| Code | Level | What it checks in Python | Target |
|---|---|---|---|
| TSP-001 | check | A folder or `.py` file cannot be read. The rest is still read. | both |
| TSP-002 | check | `ast.parse` raises a syntax error. Only the first error per file is reported, at a byte column. That file is then left out. | both |
| TSP-006 | check | A folder that is not a Python identifier (or is a keyword), such as `pay-old` or `class`, and that holds `.py` files somewhere below it. Those files cannot be imported as a package, so they are not read. A folder without `.py` files, such as `*.egg-info`, is ignored. | both |
| TSV-006 | check | A module-level name is bound twice in one module (by `def`, `class` or an assignment). `_` and `@overload` defs may repeat. A second `Funcs` anywhere in the package is also reported. | both |
| TSV-007 | check | `Funcs` cannot be read statically. It must be `Funcs = Registry({...})`, where `Registry` comes from `toulmin` under any alias. Every key must be a string literal and every value `FuncEntry(fn=name, usage="...")`, with keywords only and a literal usage (which may be left out). A key written twice is also reported. If the call or a key cannot be read, TSV-010 is not reported for that package. | both |
| TSV-008 | check | A `Funcs` entry is not a rule or do function of its own package. This covers: no `fn`; an `fn` that is not a name; a name that is not the snake_case of the key (`"IsPaid"` → `is_paid`); a function not declared in this package (it must be defined in the Funcs module or imported from a module of the package); a private function (`_x`); generic, `async`, `*args`, `**kwargs` or keyword-only parameters; and any other signature. The value form `-> tuple[Any, Exception]` gets its own deprecation message. | both |
| TSV-009 | check | The usage is rejected by `toulmin.parse_usage` (kebab-case names, `"*"` only alone and only in `in:`, Go type expressions, only the `in`/`out` sections). A rule with `out:` is also reported. | both |
| TSV-010 | check | A public module-level function with a rule or do signature is not registered in its package's `Funcs`. | both |
| TSV-011 | check | Custom code does I/O. This covers imports of database, network, process, file-helper and cloud libraries (any form of `import` or `from … import`, including a function-local one), calls of file and process functions (`open`, `os.remove`, `os.path.exists`, `pathlib.Path`, `os.system`, …) through any alias, and `from os import *`. | custom |
| TSV-012 | check | tangostd code imports a SQL database module (the list in tangostd/py `tests/test_no_db.py`): `sqlite3`, `sqlalchemy`, `psycopg`, `psycopg2`, `psycopg_pool`, `asyncpg` or `pg8000`. Importing a package read in the same run that reaches one of them is also reported, with the import chain in the message. Relative imports are resolved. | std |
| TSV-013 | check | A tangostd `interface.yaml` declares a database contract. It uses the same signs as Go: `query:` ports, `canonical_ddl`/`canonical_queries`, DDL, SQL statements and `postgres`. | std |

A rule is `def f(ctx: Context, specs: Specs) -> tuple[float, Any]`. The
older `tuple[bool, Any]` still works but is deprecated. A do is
`def f(ctx: Context, specs: Specs) -> None`. `Context` and `Specs` must
come from `toulmin`. `Any` and `Tuple` may come from `typing`. Parameter
names are free, and string annotations are parsed too.

## Differences from Go

- **Codes not reported.**
  - TSP-003, TSP-004 and TSV-002 are the yongol specs layout rules, and yongol only uses Go.
  - TSP-005 (`_`-prefixed names that the go tool ignores) does not apply: in Python a leading `_` only marks something private.
  - TSV-001 (package clause) and TSV-003 (`package main`) do not apply: Python has neither.
  - TSV-004 and TSV-005 are retired.
- **The codes.yaml examples are Go.** The tests use Python examples for each code instead.
- **Packages.** A package is a folder of `.py` files, named by its dotted import path. The path comes from walking up through folders that hold an `__init__.py`, for example `tangostd.expression`.
- **Duplicates (TSV-006) are per module.** Each Python module has its own namespace, so the same name in two modules of one package is fine. Only `Funcs` is checked across the whole package.
- **Registry keys.** As in toulmin/py, the key is the Go name and `fn` is its snake_case, not the same name as in Go.
- **Syntax errors (TSP-002).** `ast` stops at the first syntax error, so a file gets at most one.
- **The I/O rule (TSV-011).**
  - It is the Python counterpart of Go's import list and `os` file functions. It also covers the builtin `open`, `io.open`, `pathlib.Path`, `os.path` checks and the process functions of `os`.
  - No file is exempt. Go exempts `yongl import` generated files, but yongol only generates Go.
- **The std marker** is the `pyproject.toml` project name. Go uses the `go.mod` module path.

## Tests

```sh
~/venv/geul/bin/python3 -I -m pytest -q
```

The tests also check `~/6-github/toulminhq/tangostd/py` and expect no diagnostics.
That test is skipped when the folder is missing.

## License

MIT. See [LICENSE](../LICENSE).

### Case properties

Before numbered statements, use `- Cycles are allowed.`, `- Alpha is 1.5.` and `- Exponent is 2.` at most once each in any order. Cases default to acyclic evaluation with alpha and exponent 1. Both accept finite positive decimals independently of cycle permission. Only rebuttal cycles reaching a single general claim are allowed.

Before the numbered case steps, use `- Alpha is ctx["tune"]["alpha"].` or `- Exponent is ctx["power"].`. Each property accepts one constant or context reference and defaults to 1 when omitted. To use a prior verdict, map it to a positive finite number in the workflow and store it in context. Each evaluation reads the values once and holds them fixed through all cycles. Missing or invalid referenced values fail evaluation.
