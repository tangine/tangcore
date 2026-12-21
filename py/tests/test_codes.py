"""The codes reported here are codes of go/pkg/custom/codes.yaml (the single source)."""
from __future__ import annotations

import os
import re

import pytest
import yaml

from tangdown.custom import codes
from tangdown.custom.diagnostic import Diagnostic, code_level

CODES_YAML = os.path.join(os.path.dirname(__file__), "..", "..", "go", "pkg", "custom", "codes.yaml")


def load_codes() -> dict[str, dict]:
    with open(CODES_YAML, encoding="utf-8") as f:
        return {e["code"]: e for e in yaml.safe_load(f)}


def go_name(const: str) -> str:
    """CODE_FUNCS_LITERAL -> CodeFuncsLiteral."""
    return "".join(w if w in ("IO", "DB") else w.capitalize() for w in const.split("_"))


@pytest.mark.parametrize("const,code", sorted(codes.ALL.items()))
def test_code_is_live_in_codes_yaml(const, code):
    entry = load_codes().get(code)
    assert entry is not None, f"{code} is not in codes.yaml"
    assert not entry.get("retired"), f"{code} is retired"
    assert entry.get("name") == go_name(const)


def test_all_lists_every_constant():
    consts = {k: v for k, v in vars(codes).items() if re.fullmatch(r"CODE_[A-Z_]+", k)}
    assert consts == codes.ALL


def test_layout_codes_are_not_reported():
    # yongol specs layout (TSP-003, TSP-004, TSV-002), Go-only package rules (TSP-005,
    # TSV-001, TSV-003) and retired codes are not reported in Python.
    assert not {"TSP-003", "TSP-004", "TSP-005", "TSV-001", "TSV-002", "TSV-003",
                "TSV-004", "TSV-005"} & set(codes.ALL.values())


def test_level_comes_from_the_kind_letter():
    assert code_level("TSP-001") == "check"
    assert code_level("TSV-010") == "check"
    assert code_level("TSL-001") == "lint"
    with pytest.raises(ValueError):
        code_level("XYZ-1")
    assert Diagnostic("a.py", 1, 1, "TSL-001", "m").level == "lint"
