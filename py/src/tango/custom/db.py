"""tangostd only: no database access (TSV-012 imports, TSV-013 interface.yaml).

The module list and the import-chain walk follow tangostd/py's
tests/test_no_db.py; the contract signs are Go's dbContractSigns."""
from __future__ import annotations

import ast
import json
import re
from typing import TYPE_CHECKING

from .codes import CODE_DB_CONTRACT, CODE_DB_IMPORT, CODE_READ
from .diagnostic import Diagnostic

if TYPE_CHECKING:
    from .scan import Package
    from .source import PyFile

# Python counterparts of Go's database/sql, pgx and lib/pq (tangostd/py tests/test_no_db.py).
DB_MODULES = ["sqlite3", "sqlalchemy", "psycopg", "psycopg2", "psycopg_pool", "asyncpg", "pg8000"]

DB_CONTRACT_SIGNS = [
    (re.compile(rb"(?m)^\s*-?\s*query:"), "a SQL port (ports[].query)"),
    (re.compile(rb"(?m)^\s*canonical_(ddl|queries):"), "canonical_ddl or canonical_queries"),
    (re.compile(rb"(?i)\b(create|alter|drop)\s+(table|index)\b"), "a DDL statement"),
    (re.compile(rb"(?i)\binsert\s+into\b|\bdelete\s+from\b|\bupdate\s+\w+\s+set\b|\bselect\b.+?\bfrom\b"), "a SQL query statement"),
    (re.compile(rb"(?i)postgres"), "a postgres implementation contract"),
]

DB_ROUTE = "tangostd does not access a database: the database belongs to yongol models called by TANGO documents"


def under(module: str, names: list[str]) -> bool:
    """Whether module is one of names or below one of them (dotted)."""
    return any(module == n or module.startswith(n + ".") for n in names)


def is_db_import(module: str) -> bool:
    return under(module, DB_MODULES)


def db_contract(path: str) -> list[Diagnostic]:
    """One TSV-013 per contract sign found in interface.yaml, at its first match."""
    try:
        with open(path, "rb") as f:
            src = f.read()
    except OSError as e:
        return [Diagnostic(path, 0, 0, CODE_READ, e.strerror or str(e))]
    diags = []
    for pattern, reason in DB_CONTRACT_SIGNS:
        m = pattern.search(src)
        if m is None:
            continue
        before = src[: m.start()]
        line = before.count(b"\n") + 1
        col = m.start() - (before.rfind(b"\n") + 1) + 1
        diags.append(Diagnostic(path, line, col, CODE_DB_CONTRACT,
                                f"interface.yaml declares {reason}, making an injected store a database; {DB_ROUTE}"))
    return diags


def resolve_relative(pkg: str, level: int, module: str | None) -> str | None:
    """Absolute name of `from <level dots><module> import` written in package pkg."""
    parts = pkg.split(".")
    if level - 1 >= len(parts):
        return None
    base = parts[: len(parts) - (level - 1)]
    return ".".join(base + ([module] if module else []))


def _in_run(module: str, names: set[str]) -> str | None:
    """The package read in this run that module is, or is a module of."""
    m = module
    while m:
        if m in names:
            return m
        m = m.rpartition(".")[0]
    return None


def file_imports(pkg: str, f: "PyFile", names: set[str]) -> list[tuple[str, int, int]]:
    """The modules f imports, each with the position to report it at.
    `from m import x` stands for m.x when that is a database module or a
    package of this run, else for m."""
    out: list[tuple[str, int, int]] = []
    for node in ast.walk(f.tree):
        if isinstance(node, ast.Import):
            for a in node.names:
                out.append((a.name, a.lineno, a.col_offset + 1))
        elif isinstance(node, ast.ImportFrom):
            base = node.module if node.level == 0 else resolve_relative(pkg, node.level, node.module)
            if not base:
                continue
            line, col = f.module_pos(node)
            if is_db_import(base):
                out.append((base, line, col))
                continue
            whole = False
            for a in node.names:
                sub = base + "." + a.name
                if a.name != "*" and (is_db_import(sub) or sub in names):
                    out.append((sub, a.lineno, a.col_offset + 1))
                elif not whole:
                    out.append((base, line, col))
                    whole = True
    return out


def db_import_chain(pkg: str, imports: dict[str, list[tuple[str, int, int, str]]],
                    seen: set[str]) -> list[str] | None:
    """The import chain from pkg to the first database module it reaches."""
    if pkg in seen:
        return None
    seen.add(pkg)
    names = set(imports)
    for module, _, _, _ in imports.get(pkg, []):
        if is_db_import(module):
            return [pkg, module]
        inner = _in_run(module, names)
        if inner is None or inner == pkg:
            continue
        chain = db_import_chain(inner, imports, seen)
        if chain is not None:
            return [pkg] + chain
    return None


def db_import_diags(packages: list["Package"]) -> list[Diagnostic]:
    """TSV-012 at every import that is, or leads through packages of this run
    to, a database module."""
    names = {p.name for p in packages}
    imports: dict[str, list[tuple[str, int, int, str]]] = {}
    for p in packages:
        lst = imports.setdefault(p.name, [])
        for f in p.files:
            lst.extend((m, line, col, f.path) for m, line, col in file_imports(p.name, f, names))
    diags = []
    for pkg, lst in imports.items():
        for module, line, col, path in lst:
            chain = [pkg, module]
            inner = _in_run(module, names)
            if not is_db_import(module):
                if inner is None or inner == pkg:
                    continue
                rest = db_import_chain(inner, imports, set())
                if rest is None:
                    continue
                chain = [pkg] + rest
            diags.append(Diagnostic(path, line, col, CODE_DB_IMPORT,
                                    f"{pkg} imports {json.dumps(module, ensure_ascii=False)}, which accesses a database "
                                    f"({' → '.join(chain)}); {DB_ROUTE}"))
    return diags
