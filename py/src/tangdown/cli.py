"""The command line for gen and check custom.

Exit status: 0 success (lint only too), 1 check diagnostics or a path that
cannot be read, 2 usage mistake, 3 internal error (a tangdown bug)."""

from __future__ import annotations

import os
import sys
import traceback
from typing import TextIO

from .custom import check_dir

ROOT_USAGE = """Usage:
  tangdown [command]

Available Commands:
  gen         Generate Python from TANGEUL Markdown
  check       Check documents and host functions

Flags:
  -h, --help   help for tangdown
"""

CHECK_USAGE = """Usage:
  tangdown check [command]

Available Commands:
  custom      Check Python host functions (rule, do) against the function contract

Flags:
  -h, --help   help for check
"""

CUSTOM_USAGE = """Usage:
  tangdown check custom [PATH] [flags]

Flags:
  -h, --help   help for custom
"""

CUSTOM_LONG = """Check the Python host functions (rule and do) under PATH against the
function contract: Python syntax, package rules, the
Funcs = Registry({...}) registration (every public rule or do function
registered, every entry a rule or do function of the package, usage valid)
and the target's own rule. Only the standard ast module is used: nothing is
imported or run.

PATH ("." when omitted) is a folder: one package, or a tree of packages read
recursively.

The target is decided by the nearest pyproject.toml at or above PATH, with no
flag: the tangstd project ([project] name tangstd) may not access a
database (TSV-012 imports, TSV-013 interface.yaml contracts); any other code
is custom and may not do I/O (TSV-011).

Every diagnostic is one line on stdout, sorted by file, line, column and
code, followed by a count:

  file:line:col: CODE [level]: message
  check N, lint M

CODE is TSP-NNN (parse) or TSV-NNN (validate), level check; TSL-NNN would
be lint. With a check diagnostic the exit status is 1.

"""


class UsageError(Exception):
    def __init__(self, message: str, usage: str) -> None:
        super().__init__(message)
        self.usage = usage


def main(
    argv: list[str] | None = None,
    stdout: TextIO | None = None,
    stderr: TextIO | None = None,
) -> int:
    out = stdout or sys.stdout
    err = stderr or sys.stderr
    args = sys.argv[1:] if argv is None else argv
    try:
        return _run(args, out, err)
    except UsageError as e:
        err.write(f"Error: {e}\n{e.usage}")
        return 2
    except Exception as e:  # a tangdown bug
        err.write(
            f"tangdown: internal error (please report this bug): {e}\n{traceback.format_exc()}"
        )
        return 3


def _split(args: list[str], usage: str) -> tuple[bool, list[str]]:
    """(help asked, positional args); an unknown flag is a usage mistake."""
    pos: list[str] = []
    help_ = False
    rest = False
    for a in args:
        if rest or a == "-" or not a.startswith("-"):
            pos.append(a)
        elif a == "--":
            rest = True
        elif a in ("-h", "--help"):
            help_ = True
        else:
            raise UsageError(
                f"unknown flag: {a}"
                if a.startswith("--")
                else f"unknown shorthand flag: {a!r} in {a}",
                usage,
            )
    return help_, pos


def _run(args: list[str], out: TextIO, err: TextIO) -> int:
    if not args or args[0] in ("-h", "--help"):
        out.write(ROOT_USAGE)
        return 0
    if args[0] == "gen":
        return _generate(args[1:], out, err)
    if args[0] != "check":
        raise UsageError(f'unknown command "{args[0]}" for "tangdown"', ROOT_USAGE)
    if len(args) == 1 or args[1] in ("-h", "--help"):
        out.write(CHECK_USAGE)
        return 0
    if args[1] != "custom":
        raise UsageError(f'unknown command "{args[1]}" for "tangdown check"', CHECK_USAGE)
    help_, pos = _split(args[2:], CUSTOM_USAGE)
    if help_:
        out.write(CUSTOM_LONG + CUSTOM_USAGE)
        return 0
    if len(pos) > 1:
        raise UsageError(f"accepts at most 1 arg(s), received {len(pos)}", CUSTOM_USAGE)
    return check_custom(pos[0] if pos else ".", out, err)


def check_custom(path: str, out: TextIO, err: TextIO) -> int:
    try:
        os.stat(path)
    except OSError as e:
        err.write(f"stat {path}: {(e.strerror or str(e)).lower()}\n")
        return 1
    if not os.path.isdir(path):
        err.write(f"{path}: not a folder\n")
        return 1
    diags = check_dir(path)
    for d in diags:
        out.write(str(d) + "\n")
    checks = sum(1 for d in diags if d.level == "check")
    lints = len(diags) - checks
    out.write(f"check {checks}, lint {lints}\n")
    if checks:
        err.write(f"{path}: {checks} check diagnostics\n")
        return 1
    return 0


def _generate(args, out, err):
    from pathlib import Path
    from .generate import generate

    usage = "Usage: tangdown gen PATH [-t py] -o OUT\n"
    if "-h" in args or "--help" in args:
        out.write(usage)
        return 0
    options, pos = {}, []
    it = iter(args)
    for token in it:
        if token in ("-t", "--target", "-o", "--out"):
            key = "out" if token in ("-o", "--out") else "target"
            options[key] = next(it, None)
        elif token.startswith("-"):
            raise UsageError(f"unknown flag {token}", usage)
        else:
            pos.append(token)
    if (
        len(pos) != 1
        or not options.get("out")
        or options.get("target", "py") not in ("py", "python")
    ):
        raise UsageError("expected one input, Python target and output path", usage)
    try:
        output = generate(Path(pos[0]), Path(options["out"]))
    except (OSError, ValueError, SyntaxError) as e:
        err.write(f"{e}\n")
        return 1
    out.write(f"{output}\n")
    return 0
