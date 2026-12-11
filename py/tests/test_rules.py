"""Each reported code: a bad example gives it, a good example gives nothing."""
from __future__ import annotations

import os
import sys

import pytest

from conftest import GOOD_DO, GOOD_FUNCS, GOOD_PAY, GOOD_RULE

FUNCS_ONE = '''\
from toulmin import FuncEntry, Registry

from .charge import charge

Funcs = Registry({{
    "Charge": FuncEntry(fn={fn}, usage="""{usage}"""),
}})
'''


def codes(diags):
    return [d.code for d in diags]


def pay_with(**files):
    """The good pay package with some files replaced (key a/b.py -> 'a/b.py')."""
    out = dict(GOOD_PAY)
    for k, v in files.items():
        out["pay/" + k.replace("__", ".")] = v
    return out


# --- good ---

def test_good_package(tree):
    _, diags = tree(GOOD_PAY)
    assert diags == []


def test_good_std_package(tree):
    _, diags = tree(GOOD_PAY, project="tangostd")
    assert diags == []


def test_good_without_project(tree):
    _, diags = tree(GOOD_PAY, project=None)
    assert diags == []


def test_good_single_file_and_aliases(tree):
    _, diags = tree({"calc/calc.py": '''\
import typing
import toulmin as tm


def is_high(ctx: "tm.Context", specs: tm.Specs) -> typing.Tuple[float, typing.Any]:
    return 0.0, None


def _helper(ctx: tm.Context, specs: tm.Specs) -> None:
    return None


Funcs = tm.Registry({"IsHigh": tm.FuncEntry(fn=is_high)})
'''})
    assert diags == []


def test_good_package_without_rule_or_do(tree):
    _, diags = tree({"util/util.py": "def add(a: int, b: int) -> int:\n    return a + b\n"})
    assert diags == []


def test_test_files_hidden_and_pycache_are_skipped(tree):
    _, diags = tree({**GOOD_PAY,
                     "pay/test_pay.py": "def (:\n",
                     "pay/conftest.py": "def (:\n",
                     "pay/__pycache__/x.py": "def (:\n",
                     ".venv/lib/bad.py": "def (:\n"})
    assert diags == []


# --- TSP-001 ---

@pytest.mark.skipif(sys.platform == "win32" or os.geteuid() == 0, reason="needs file permissions")
def test_tsp001_unreadable(tree, tmp_path):
    root, _ = tree(GOOD_PAY)
    p = os.path.join(root, "pay", "charge.py")
    os.chmod(p, 0)
    try:
        from tango.custom import check_dir
        diags = check_dir(root)
    finally:
        os.chmod(p, 0o644)
    assert "TSP-001" in codes(diags)
    assert any(d.file == p for d in diags if d.code == "TSP-001")


# --- TSP-002 ---

def test_tsp002_syntax_error_byte_column(tree):
    root, diags = tree({"pay/pay.py": 'x = "가나"; def\n'})
    assert codes(diags) == ["TSP-002"]
    d = diags[0]
    assert (d.line, d.col) == (1, len('x = "가나"; '.encode()) + 1)


def test_tsp002_file_left_out(tree):
    _, diags = tree(pay_with(charge__py="def charge(:\n"))
    # charge.py did not parse: its function is unknown, so the entry names nothing
    assert codes(diags) == ["TSP-002", "TSV-008"]


# --- TSP-006 ---

def test_tsp006_folder_name(tree):
    root, diags = tree({**GOOD_PAY, "pay-old/pay.py": "x = 1\n"})
    assert codes(diags) == ["TSP-006"]
    assert diags[0].file == os.path.join(root, "pay-old")


def test_tsp006_keyword_folder(tree):
    _, diags = tree({"class/x.py": "x = 1\n"})
    assert codes(diags) == ["TSP-006"]


def test_tsp006_folder_without_python_is_ignored(tree):
    _, diags = tree({**GOOD_PAY, "pay.egg-info/PKG-INFO": "Name: pay\n", "assets-v1/a.txt": "a\n"})
    assert diags == []


# --- TSV-006 ---

def test_tsv006_duplicate_in_module(tree):
    _, diags = tree({"pay/rate.py": "def rate() -> int:\n    return 1\n\n\nrate = 2\n"})
    assert codes(diags) == ["TSV-006"]
    assert (diags[0].line, diags[0].col) == (5, 1)


def test_tsv006_same_name_in_two_modules_is_fine(tree):
    _, diags = tree({"pay/a.py": "def rate() -> int:\n    return 1\n", "pay/b.py": "rate = 2\n"})
    assert diags == []


def test_tsv006_overload_and_underscore_may_repeat(tree):
    _, diags = tree({"pay/a.py": '''\
from typing import overload


@overload
def f(x: int) -> int: ...
@overload
def f(x: str) -> str: ...
def f(x):
    return x


_ = 1
_ = 2
'''})
    assert diags == []


def test_tsv006_second_funcs(tree):
    _, diags = tree({**GOOD_PAY, "pay/more.py": "from toulmin import Registry\n\nFuncs = Registry({})\n"})
    assert codes(diags) == ["TSV-006"]
    assert "Funcs is declared again in pay" in diags[0].message


# --- TSV-007 ---

def test_tsv007_not_a_registry_literal(tree):
    _, diags = tree(pay_with(funcs__py='''\
from toulmin import Registry


def new_funcs() -> Registry:
    return Registry({})


Funcs = new_funcs()
'''))
    # TSV-010 is not reported: the registered names are unknown
    assert codes(diags) == ["TSV-007"]


def test_tsv007_registry_not_from_toulmin(tree):
    _, diags = tree(pay_with(funcs__py="Registry = dict\n\nFuncs = Registry({})\n"))
    assert codes(diags) == ["TSV-007"]


def test_tsv007_key_not_string_literal(tree):
    _, diags = tree(pay_with(funcs__py=GOOD_FUNCS.replace('"Charge"', "CHARGE").replace(
        "Funcs =", 'CHARGE = "Charge"\n\nFuncs =')))
    assert codes(diags) == ["TSV-007"]


def test_tsv007_entry_not_func_entry(tree):
    _, diags = tree(pay_with(funcs__py=GOOD_FUNCS.replace("FuncEntry(fn=charge,", "dict(fn=charge,")))
    # the key still counts as registered: no TSV-010 for charge
    assert codes(diags) == ["TSV-007"]
    assert "Funcs entry Charge is not a FuncEntry call" in diags[0].message


def test_tsv007_usage_not_literal(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace(
        'usage=""""""', "usage=USAGE").replace("Funcs =", 'USAGE = ""\n\nFuncs =')))
    assert "TSV-007" in codes(diags)


def test_tsv007_unknown_field(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace(
        'usage=""""""', 'usage="", doc="x"')))
    assert "TSV-007" in codes(diags)
    assert any("unknown field doc" in d.message for d in diags)


def test_tsv007_positional_entry(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace(
        'fn=charge, usage=""""""', "charge")))
    assert "TSV-007" in codes(diags)


def test_tsv007_key_written_twice(tree):
    _, diags = tree(pay_with(funcs__py=GOOD_FUNCS.replace(
        '    "IsPaid"', '    "Charge": FuncEntry(fn=charge),\n    "IsPaid"')))
    assert codes(diags) == ["TSV-007"]


# --- TSV-008 ---

@pytest.mark.parametrize("fn,why", [
    ("charge_it", "the function name must be charge"),
    ("lambda ctx, specs: None", "not the name of a function"),
])
def test_tsv008_fn(tree, fn, why):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn=fn, usage="")))
    assert "TSV-008" in codes(diags)
    assert any(why in d.message for d in diags if d.code == "TSV-008")


def test_tsv008_fn_not_declared(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace(
        "from .charge import charge", "charge = print")))
    assert any(d.code == "TSV-008" and "not a function declared in this package" in d.message for d in diags)


def test_tsv008_no_fn(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace("fn=charge, ", "")))
    assert "TSV-008" in codes(diags)
    assert any("has no fn" in d.message for d in diags)


def test_tsv008_fn_of_another_package(tree):
    _, diags = tree({
        **pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="").replace(
            "from .charge import charge", "from bill.charge import charge")),
        "bill/__init__.py": "",
        "bill/charge.py": GOOD_DO,
        "bill/funcs.py": FUNCS_ONE.format(fn="charge", usage=""),
    })
    assert any(d.code == "TSV-008" and "not a function declared in this package" in d.message for d in diags)


@pytest.mark.parametrize("sig,why", [
    ("(ctx: Context, specs: Specs) -> bool", "is neither a rule"),
    ("(ctx: Context) -> None", "is neither a rule"),
    ("(ctx: Context, specs: Specs, *rest) -> None", "is neither a rule"),
    ("(ctx: Context, specs: Specs) -> tuple[Any, Exception]", "deprecated value signature"),
    ("[T](ctx: Context, specs: Specs) -> None", "has type parameters"),
])
def test_tsv008_signature(tree, sig, why):
    body = ("from typing import Any\n\nfrom toulmin import Context, Specs\n\n\n"
            f"def charge{sig}:\n    return None\n")
    _, diags = tree(pay_with(charge__py=body))
    assert any(d.code == "TSV-008" and why in d.message for d in diags), diags


def test_tsv008_async(tree):
    _, diags = tree(pay_with(charge__py=GOOD_DO.replace("def charge", "async def charge")))
    assert any(d.code == "TSV-008" and "async" in d.message for d in diags)


def test_tsv008_context_not_from_toulmin(tree):
    _, diags = tree(pay_with(charge__py=GOOD_DO.replace("from toulmin import Context, Specs",
                                                        "from toulmin import Specs\n\nContext = dict")))
    assert any(d.code == "TSV-008" and "is neither a rule" in d.message for d in diags)


def test_tsv008_bool_rule_still_accepted(tree):
    _, diags = tree(pay_with(is_paid__py=GOOD_RULE.replace("tuple[float, Any]", "tuple[bool, Any]")))
    assert diags == []


def test_tsv008_private_fn(tree):
    files = {
        "calc/calc.py": '''\
from toulmin import Context, FuncEntry, Registry, Specs


def _go(ctx: Context, specs: Specs) -> None:
    return None


Funcs = Registry({"_Go": FuncEntry(fn=_go)})
''',
    }
    _, diags = tree(files)
    assert any(d.code == "TSV-008" and "not public" in d.message for d in diags)


# --- TSV-009 ---

@pytest.mark.parametrize("usage", [
    "\nin:\n  OrderID: string\n",       # not kebab-case
    "\nin:\n  \"*\": any\n  id: string\n",  # wildcard not alone
    "\nout:\n  \"*\": any\n",            # wildcard only in in:
    "\nin:\n  id: not a type!\n",        # not a Go type
    "\nfoo:\n  id: string\n",            # unknown section
])
def test_tsv009_usage(tree, usage):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage=usage)))
    assert codes(diags).count("TSV-009") == 1


def test_tsv009_rule_with_out(tree):
    funcs = GOOD_FUNCS.replace('in:\n  "*": any', 'out:\n  paid: bool')
    _, diags = tree(pay_with(funcs__py=funcs))
    assert codes(diags) == ["TSV-009"]
    assert "a rule has no out:" in diags[0].message


# --- TSV-010 ---

def test_tsv010_unregistered(tree):
    _, diags = tree(pay_with(funcs__py=FUNCS_ONE.format(fn="charge", usage="")))
    assert codes(diags) == ["TSV-010"]
    d = diags[0]
    assert d.file.endswith(os.path.join("pay", "is_paid.py"))
    assert (d.line, d.col) == (8, 5)
    assert "public rule function is_paid is not in Funcs of pay" in d.message


def test_tsv010_no_funcs_at_all(tree):
    _, diags = tree({"calc/calc.py": GOOD_DO})
    assert codes(diags) == ["TSV-010"]


def test_tsv010_private_function_need_not_register(tree):
    _, diags = tree({"calc/calc.py": GOOD_DO.replace("def charge", "def _charge")})
    assert diags == []


# --- TSV-011 (custom only) ---

@pytest.mark.parametrize("src", [
    "import requests\n",
    "import urllib.request as r\n",
    "from urllib import request\n",
    "from sqlalchemy.orm import Session\n",
    "import subprocess\n",
    "import shutil\n",
    "import os\n\nos.remove('x')\n",
    "import os.path\n\nos.path.exists('x')\n",
    "from os import remove\n\nremove('x')\n",
    "from os import *\n",
    "from pathlib import Path\n\nPath('x').read_text()\n",
    "open('x')\n",
    "def f():\n    import psycopg\n",
])
def test_tsv011_io(tree, src):
    _, diags = tree({**GOOD_PAY, "pay/store.py": src})
    assert codes(diags) == ["TSV-011"], diags


def test_tsv011_position(tree):
    _, diags = tree({**GOOD_PAY, "pay/store.py": "from json import dumps\nfrom http import client\n"})
    assert codes(diags) == ["TSV-011"]
    assert (diags[0].line, diags[0].col) == (2, 18)
    assert '"http.client"' in diags[0].message


@pytest.mark.parametrize("src", [
    "import os\n\nx = os.environ.get('A')\n",
    "import json\nimport math\n",
    "from urllib.parse import quote\n",
    "def open(p):\n    return p\n\n\nopen('x')\n",
])
def test_tsv011_pure_code(tree, src):
    _, diags = tree({**GOOD_PAY, "pay/store.py": src})
    assert diags == []


def test_tsv011_not_in_std(tree):
    _, diags = tree({**GOOD_PAY, "pay/store.py": "import requests\nopen('x')\n"}, project="tangostd")
    assert diags == []


# --- TSV-012 (std only) ---

def test_tsv012_direct(tree):
    _, diags = tree({**GOOD_PAY, "pay/store.py": "import sqlite3\n"}, project="tangostd")
    assert codes(diags) == ["TSV-012"]
    assert '(pay → sqlite3)' in diags[0].message


def test_tsv012_from_import_position(tree):
    _, diags = tree({**GOOD_PAY, "pay/store.py": "from psycopg.rows import dict_row\n"}, project="tangostd")
    assert codes(diags) == ["TSV-012"]
    assert (diags[0].line, diags[0].col) == (1, 6)


def test_tsv012_chain(tree):
    files = {
        **GOOD_PAY,
        "pay/store.py": "from ..dbx import conn\n",
        "dbx/__init__.py": "",
        "dbx/conn.py": "import asyncpg\n",
        "__init__.py": "",
    }
    root, diags = tree(files, project="tangostd")
    top = os.path.basename(root)
    found = {d.message.split(" imports ")[0]: d for d in diags if d.code == "TSV-012"}
    assert set(found) == {f"{top}.pay", f"{top}.dbx"}
    assert f"({top}.pay → {top}.dbx → asyncpg)" in found[f"{top}.pay"].message


def test_tsv012_not_in_custom(tree):
    _, diags = tree({**GOOD_PAY, "pay/store.py": "import sqlite3\n"})
    assert codes(diags) == ["TSV-011"]


# --- TSV-013 (std only) ---

def test_tsv013_contract(tree):
    yaml_text = "ports:\n  - name: get\n    query: SELECT id FROM users\n"
    root, diags = tree({**GOOD_PAY, "pay/interface.yaml": yaml_text}, project="tangostd")
    assert codes(diags) == ["TSV-013", "TSV-013"]
    assert {(d.line, d.col) for d in diags} == {(3, 1), (3, 12)}
    assert all(d.file == os.path.join(root, "pay", "interface.yaml") for d in diags)


def test_tsv013_clean_contract(tree):
    _, diags = tree({**GOOD_PAY, "pay/interface.yaml": "store:\n  get: key -> value\n"}, project="tangostd")
    assert diags == []


def test_tsv013_not_in_custom(tree):
    _, diags = tree({**GOOD_PAY, "pay/interface.yaml": "canonical_ddl: x\n"})
    assert diags == []
