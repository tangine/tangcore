"""A parsed .py file: positions and the names its imports bind."""
from __future__ import annotations

import ast
import re
from dataclasses import dataclass, field

from .codes import CODE_READ, CODE_SYNTAX
from .diagnostic import Diagnostic

_DEF = re.compile(rb"(?:async\s+)?def\s+|class\s+")
_FROM = re.compile(rb"from\s+")


@dataclass
class PyFile:
    """One .py file that parsed. bindings maps every name an import of the
    file binds (anywhere in it) to the dotted name it stands for:
    `import os` -> os: os, `import os.path as p` -> p: os.path,
    `from tangine import Registry as R` -> R: tangine.Registry."""
    path: str
    src: bytes
    tree: ast.Module
    lines: list[bytes] = field(default_factory=list)
    bindings: dict[str, str] = field(default_factory=dict)

    def pos(self, node: ast.AST) -> tuple[int, int]:
        """1-based line and byte column of node (ast columns are UTF-8 byte offsets)."""
        return node.lineno, node.col_offset + 1

    def at(self, node: ast.AST, code: str, message: str) -> Diagnostic:
        line, col = self.pos(node)
        return Diagnostic(self.path, line, col, code, message)

    def _after(self, node: ast.AST, pattern: re.Pattern[bytes]) -> tuple[int, int]:
        line = self.lines[node.lineno - 1] if node.lineno - 1 < len(self.lines) else b""
        m = pattern.match(line, node.col_offset)
        if m is None:
            return self.pos(node)
        return node.lineno, m.end() + 1

    def name_pos(self, node: ast.FunctionDef | ast.AsyncFunctionDef | ast.ClassDef) -> tuple[int, int]:
        """Position of the name of a def or class (after `def `, `class `)."""
        return self._after(node, _DEF)

    def module_pos(self, node: ast.ImportFrom) -> tuple[int, int]:
        """Position of the module of `from <module> import ...`."""
        return self._after(node, _FROM)

    def resolve(self, node: ast.AST) -> str | None:
        """The dotted name node stands for through the file's imports: a bound
        name, or an attribute chain on one (`os.path.exists` -> os.path.exists).
        None for anything else."""
        if isinstance(node, ast.Name):
            return self.bindings.get(node.id)
        if isinstance(node, ast.Attribute):
            base = self.resolve(node.value)
            return None if base is None else base + "." + node.attr
        return None


def import_bindings(tree: ast.Module) -> dict[str, str]:
    """Names bound by the absolute imports of tree (first binding wins).
    `from x import *` binds nothing here."""
    out: dict[str, str] = {}
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            for a in node.names:
                if a.asname:
                    out.setdefault(a.asname, a.name)
                else:
                    top = a.name.split(".")[0]
                    out.setdefault(top, top)
        elif isinstance(node, ast.ImportFrom) and node.level == 0 and node.module:
            for a in node.names:
                if a.name != "*":
                    out.setdefault(a.asname or a.name, node.module + "." + a.name)
    return out


def parse_file(path: str) -> tuple[PyFile | None, list[Diagnostic]]:
    """Read and parse path. A file that cannot be read is TSP-001; a syntax
    error is TSP-002 (ast stops at the first one) and the file is left out."""
    try:
        with open(path, "rb") as f:
            src = f.read()
    except OSError as e:
        return None, [Diagnostic(path, 0, 0, CODE_READ, e.strerror or str(e))]
    try:
        tree = ast.parse(src, path)
    except SyntaxError as e:
        return None, [Diagnostic(path, e.lineno or 0, _byte_col(e), CODE_SYNTAX, e.msg)]
    except ValueError as e:  # e.g. source the decoder rejects outright
        return None, [Diagnostic(path, 0, 0, CODE_SYNTAX, str(e))]
    lines = src.split(b"\n")
    return PyFile(path, src, tree, lines, import_bindings(tree)), []


def _byte_col(e: SyntaxError) -> int:
    """SyntaxError.offset counts characters from 1; the column unit is bytes."""
    if not e.offset:
        return 0
    if not e.text:
        return e.offset
    return len(e.text[: e.offset - 1].encode("utf-8", "surrogatepass")) + 1
