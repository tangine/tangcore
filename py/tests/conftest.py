from __future__ import annotations

import os
import textwrap

import pytest

from tangdown.custom import check_dir

GOOD_RULE = '''\
from __future__ import annotations

from typing import Any

from tangine import Context, Specs


def is_paid(ctx: Context, specs: Specs) -> tuple[float, Any]:
    return 1.0, None
'''

GOOD_DO = '''\
from tangine import Context, Specs


def charge(ctx: Context, specs: Specs) -> None:
    return None
'''

GOOD_FUNCS = '''\
from tangine import FuncEntry, Registry

from .charge import charge
from .is_paid import is_paid

Funcs = Registry({
    "Charge": FuncEntry(fn=charge, usage="""
in:
  order-id: string
"""),
    "IsPaid": FuncEntry(fn=is_paid, usage="""
in:
  "*": any
"""),
})
'''

GOOD_PAY = {
    "pay/__init__.py": "from .funcs import Funcs\n",
    "pay/charge.py": GOOD_DO,
    "pay/is_paid.py": GOOD_RULE,
    "pay/funcs.py": GOOD_FUNCS,
}


def write_tree(root: str, files: dict[str, str], project: str | None = "custom-example") -> str:
    """Write files (path -> text) under root, with a pyproject.toml naming project."""
    if project is not None:
        files = {"pyproject.toml": f'[project]\nname = "{project}"\nversion = "0.1.0"\n', **files}
    for rel, text in files.items():
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "w", encoding="utf-8") as f:
            f.write(textwrap.dedent(text) if text.startswith("\n") else text)
    return root


@pytest.fixture
def tree(tmp_path):
    """tree(files, project=...) -> (root, diagnostics)."""
    def run(files: dict[str, str], project: str | None = "custom-example"):
        root = write_tree(str(tmp_path), files, project)
        return root, check_dir(root)
    return run


def codes(diags) -> list[str]:
    return [d.code for d in diags]
