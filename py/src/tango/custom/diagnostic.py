"""One diagnostic and its order (Go Diagnostic, String, Compare, sortDiagnostics)."""
from __future__ import annotations

import re
from dataclasses import dataclass

_CODE = re.compile(r"^TS([PVL])-\d{3}$")


def code_level(code: str) -> str:
    """The level the kind letter of code demands: P and V are check, L is lint."""
    m = _CODE.match(code)
    if m is None:
        raise ValueError(f"diagnostic code {code!r} is not TS<P|V|L>-<three digits>")
    return "lint" if m.group(1) == "L" else "check"


@dataclass(frozen=True)
class Diagnostic:
    """A problem at file:line:col (1-based line, 1-based byte column; 0 when unknown)."""
    file: str
    line: int
    col: int
    code: str
    message: str

    @property
    def level(self) -> str:
        return code_level(self.code)

    def __str__(self) -> str:
        return f"{self.file}:{self.line}:{self.col}: {self.code} [{self.level}]: {self.message}"


def sort_key(d: Diagnostic) -> tuple:
    """File, line, column, code, then message (Go sortDiagnostics)."""
    return (d.file, d.line, d.col, d.code, d.message)


def sort_diagnostics(diags: list[Diagnostic]) -> list[Diagnostic]:
    return sorted(diags, key=sort_key)
