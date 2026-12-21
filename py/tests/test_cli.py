"""Output form, order and exit codes (Go tangdowncli check custom tests)."""
from __future__ import annotations

import io
import os
import subprocess
import sys

import pytest

from conftest import GOOD_PAY, write_tree
from tangdown import cli
from tangdown.custom.diagnostic import Diagnostic, sort_diagnostics

TANGSTD_PY = os.path.expanduser("~/6-github/tangine/tangstd/py")


def run(args, cwd=None):
    out, err = io.StringIO(), io.StringIO()
    if cwd is None:
        code = cli.main(args, out, err)
    else:
        old = os.getcwd()
        os.chdir(cwd)
        try:
            code = cli.main(args, out, err)
        finally:
            os.chdir(old)
    return code, out.getvalue(), err.getvalue()


def test_diagnostic_string():
    d = Diagnostic("pay/funcs.py", 3, 7, "TSV-008", "Funcs entry Charge has no fn")
    assert str(d) == "pay/funcs.py:3:7: TSV-008 [check]: Funcs entry Charge has no fn"


def test_sort_by_file_line_col_code_message():
    ds = [
        Diagnostic("b.py", 1, 1, "TSV-006", "x"),
        Diagnostic("a.py", 2, 1, "TSV-006", "x"),
        Diagnostic("a.py", 1, 5, "TSV-010", "x"),
        Diagnostic("a.py", 1, 5, "TSV-008", "z"),
        Diagnostic("a.py", 1, 5, "TSV-008", "y"),
        Diagnostic("a.py", 1, 2, "TSV-011", "x"),
    ]
    got = [(d.file, d.line, d.col, d.code, d.message) for d in sort_diagnostics(ds)]
    assert got == [
        ("a.py", 1, 2, "TSV-011", "x"),
        ("a.py", 1, 5, "TSV-008", "y"),
        ("a.py", 1, 5, "TSV-008", "z"),
        ("a.py", 1, 5, "TSV-010", "x"),
        ("a.py", 2, 1, "TSV-006", "x"),
        ("b.py", 1, 1, "TSV-006", "x"),
    ]


def test_clean_tree(tmp_path):
    root = write_tree(str(tmp_path), GOOD_PAY)
    assert run(["check", "custom", root]) == (0, "check 0, lint 0\n", "")


def test_default_path_is_dot(tmp_path):
    root = write_tree(str(tmp_path), GOOD_PAY)
    assert run(["check", "custom"], cwd=root) == (0, "check 0, lint 0\n", "")


def test_check_diagnostics_exit_1(tmp_path):
    root = write_tree(str(tmp_path), {**GOOD_PAY, "pay/store.py": "import requests\nimport sqlite3\n"})
    code, out, err = run(["check", "custom", root])
    assert code == 1
    lines = out.splitlines()
    store = os.path.join(root, "pay", "store.py")
    assert lines[0].startswith(f"{store}:1:8: TSV-011 [check]: pay imports \"requests\"")
    assert lines[1].startswith(f"{store}:2:8: TSV-011 [check]: pay imports \"sqlite3\"")
    assert lines[2] == "check 2, lint 0"
    assert err == f"{root}: 2 check diagnostics\n"


def test_missing_path_exit_1(tmp_path):
    p = str(tmp_path / "nope")
    code, out, err = run(["check", "custom", p])
    assert (code, out) == (1, "")
    assert err.startswith(f"stat {p}: ") and "no such file" in err


def test_file_path_exit_1(tmp_path):
    p = tmp_path / "a.py"
    p.write_text("x = 1\n")
    assert run(["check", "custom", str(p)]) == (1, "", f"{p}: not a folder\n")


@pytest.mark.parametrize("args,msg", [
    (["check", "custom", "a", "b"], "Error: accepts at most 1 arg(s), received 2\n"),
    (["check", "custom", "--strict"], "Error: unknown flag: --strict\n"),
    (["check", "md"], 'Error: unknown command "md" for "tangdown check"\n'),
    (["gen"], 'Error: expected one input, Python target and output path\n'),
])
def test_usage_errors_exit_2(args, msg):
    code, out, err = run(args)
    assert (code, out) == (2, "")
    assert err.startswith(msg)
    assert "Usage:" in err


def test_help_exit_0():
    code, out, err = run(["check", "custom", "--help"])
    assert (code, err) == (0, "")
    assert "tangdown check custom [PATH]" in out


def test_internal_error_exit_3(monkeypatch, tmp_path):
    def boom(path):
        raise RuntimeError("boom")
    monkeypatch.setattr(cli, "check_dir", boom)
    code, out, err = run(["check", "custom", str(tmp_path)])
    assert code == 3
    assert err.startswith("tangdown: internal error (please report this bug): boom\n")


def test_python_m_tangdown(tmp_path):
    root = write_tree(str(tmp_path), GOOD_PAY)
    src = os.path.join(os.path.dirname(__file__), "..", "src")
    tangine = os.path.join(os.path.dirname(__file__), "..", "..", "..", "tangine", "py", "src")
    env = {**os.environ, "PYTHONPATH": os.pathsep.join([src, tangine])}
    r = subprocess.run([sys.executable, "-m", "tangdown", "check", "custom", root],
                       capture_output=True, text=True, env=env, timeout=60)
    assert (r.returncode, r.stdout, r.stderr) == (0, "check 0, lint 0\n", "")


@pytest.mark.skipif(not os.path.isdir(TANGSTD_PY), reason="tangstd/py is not checked out")
def test_tangstd_py_has_no_diagnostics():
    assert run(["check", "custom", TANGSTD_PY]) == (0, "check 0, lint 0\n", "")
