"""Checks of one package: duplicate names (TSV-006), the Funcs registry
(TSV-007, TSV-008, TSV-009) and unregistered rule and do functions (TSV-010)."""
from __future__ import annotations

import ast
import re
from dataclasses import dataclass

from tangine import parse_usage

from .codes import (CODE_DUPLICATE, CODE_FUNCS_ENTRY, CODE_FUNCS_LITERAL,
                    CODE_FUNCS_USAGE, CODE_UNREGISTERED)
from .diagnostic import Diagnostic
from .scan import Package
from .source import PyFile

FUNCS = "Funcs"
RULE, DO = "rule", "do"

PARAMS = ("tangine.Context", "tangine.Specs")
RETURNS = {
    "tuple[float,Any]": RULE,
    "tuple[bool,Any]": RULE,  # deprecated, as in tangine
    "None": DO,
}
VALUE_RETURN = "tuple[Any,Exception]"

NEITHER = ("is neither a rule def f(ctx: Context, specs: Specs) -> tuple[float, Any] "
           "nor a do def f(ctx: Context, specs: Specs) -> None (Context and Specs from tangine)")


def snake_name(go_name: str) -> str:
    """Python function name of a registry key ("JSONStatus" -> "json_status"), as tangine derives it."""
    return re.sub(r"(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])", "_", go_name).lower()


def canonical(dotted: str) -> str:
    """Spell a resolved type name the way the shapes are written."""
    parts = dotted.split(".")
    if parts[0] == "tangine":
        return "tangine." + parts[-1]
    if parts[0] in ("typing", "typing_extensions", "builtins"):
        return "tuple" if parts[-1] == "Tuple" else parts[-1]
    return dotted


def type_key(node: ast.expr | None, f: PyFile) -> str:
    """The annotation node as a name resolved through the file's imports,
    e.g. `tuple[float, Any]` -> tuple[float,Any], `Context` -> tangine.Context."""
    if node is None:
        return ""
    if isinstance(node, ast.Constant):
        if node.value is None:
            return "None"
        if isinstance(node.value, str):
            try:
                return type_key(ast.parse(node.value, mode="eval").body, f)
            except SyntaxError:
                return node.value
        return repr(node.value)
    if isinstance(node, ast.Name):
        b = f.bindings.get(node.id)
        return canonical(b) if b else node.id
    if isinstance(node, ast.Attribute):
        r = f.resolve(node)
        return canonical(r) if r else ast.unparse(node)
    if isinstance(node, ast.Subscript):
        elts = node.slice.elts if isinstance(node.slice, ast.Tuple) else [node.slice]
        return type_key(node.value, f) + "[" + ",".join(type_key(e, f) for e in elts) + "]"
    return ast.unparse(node).replace(" ", "")


def host_shape(d: ast.FunctionDef | ast.AsyncFunctionDef, f: PyFile) -> tuple[str, str]:
    """(kind, "") for a rule or do function, else ("", why not)."""
    if getattr(d, "type_params", None):
        return "", "has type parameters; a rule or do function is not generic"
    if isinstance(d, ast.AsyncFunctionDef):
        return "", "is an async def; a rule or do function is a plain def"
    a = d.args
    if a.vararg or a.kwarg or a.kwonlyargs:
        return "", NEITHER
    params = tuple(type_key(x.annotation, f) for x in a.posonlyargs + a.args)
    ret = type_key(d.returns, f)
    if params == PARAMS and ret in RETURNS:
        return RETURNS[ret], ""
    if params == PARAMS and ret == VALUE_RETURN:
        return "", ("has the deprecated value signature (ctx: Context, specs: Specs) -> tuple[Any, Exception]; "
                    "write a do function that gives its results through out: in its Usage")
    return "", NEITHER


@dataclass
class TopFunc:
    file: PyFile
    node: ast.FunctionDef | ast.AsyncFunctionDef
    kind: str
    reason: str


def _bound_names(node: ast.stmt) -> list[ast.AST]:
    """Nodes naming what a module-level statement binds (imports aside)."""
    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
        return [node]
    if isinstance(node, ast.Assign):
        out: list[ast.AST] = []
        for t in node.targets:
            out.extend(n for n in ast.walk(t) if isinstance(n, ast.Name))
        return out
    if isinstance(node, ast.AnnAssign) and node.value is not None and isinstance(node.target, ast.Name):
        return [node.target]
    return []


def _name_of(n: ast.AST) -> str:
    return n.id if isinstance(n, ast.Name) else n.name  # type: ignore[attr-defined]


def _is_overload(node: ast.AST, f: PyFile) -> bool:
    if not isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
        return False
    return any(canonical(f.resolve(d) or "") == "overload" for d in node.decorator_list)


def check_package(pkg: Package) -> list[Diagnostic]:
    diags: list[Diagnostic] = []
    funcs: tuple[PyFile, ast.AST, ast.stmt] | None = None
    tops: dict[str, TopFunc] = {}
    for f in pkg.files:
        seen: dict[str, tuple[int, int]] = {}
        for stmt in f.tree.body:
            for n in _bound_names(stmt):
                name = _name_of(n)
                at = f.name_pos(n) if not isinstance(n, ast.Name) else f.pos(n)
                if name == "_" or _is_overload(n, f):
                    continue
                if name in seen:
                    diags.append(Diagnostic(f.path, *at, CODE_DUPLICATE,
                                            f"{name} is declared again in {f.path}; first declared at {f.path}:{seen[name][0]}:{seen[name][1]}"))
                    continue
                seen[name] = at
                if name == FUNCS:
                    if funcs is None:
                        funcs = (f, n, stmt)
                    else:
                        ff, fn, _ = funcs
                        fl, fc = ff.name_pos(fn) if not isinstance(fn, ast.Name) else ff.pos(fn)
                        diags.append(Diagnostic(f.path, *at, CODE_DUPLICATE,
                                                f"{FUNCS} is declared again in {pkg.name}; first declared at {ff.path}:{fl}:{fc}"))
                if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef)) and name not in tops:
                    kind, reason = host_shape(n, f)
                    tops[name] = TopFunc(f, n, kind, reason)
    registered: set[str] | None = set()
    if funcs is not None:
        registered = _read_funcs(pkg, funcs, tops, diags)
    if registered is not None:
        for name, t in tops.items():
            if t.kind and not name.startswith("_") and name not in registered:
                diags.append(Diagnostic(t.file.path, *t.file.name_pos(t.node), CODE_UNREGISTERED,
                                        f"public {t.kind} function {name} is not in Funcs of {pkg.name}; "
                                        "TANGDOWN calls only the functions registered there"))
    return diags


def _is_tangine(node: ast.expr, f: PyFile, name: str) -> bool:
    r = f.resolve(node)
    return r is not None and canonical(r) == "tangine." + name


def _read_funcs(pkg: Package, funcs: tuple[PyFile, ast.AST, ast.stmt],
                tops: dict[str, TopFunc], diags: list[Diagnostic]) -> set[str] | None:
    """Read Funcs; the Python names it registers, or None when they are unknown."""
    f, name_node, stmt = funcs
    value = stmt.value if isinstance(stmt, (ast.Assign, ast.AnnAssign)) else None
    at = f.pos(name_node) if isinstance(name_node, ast.Name) else f.name_pos(name_node)
    lit: ast.Dict | None = None
    ok = (isinstance(value, ast.Call) and _is_tangine(value.func, f, "Registry")
          and not value.keywords and len(value.args) <= 1)
    if ok and value.args:
        lit = value.args[0] if isinstance(value.args[0], ast.Dict) else None
        ok = lit is not None
    if not ok:
        diags.append(Diagnostic(f.path, *at, CODE_FUNCS_LITERAL,
                                f"{FUNCS} in {pkg.name} is not initialized with a tangine Registry({{...}}) "
                                "call on a dict literal, so its entries cannot be read"))
        return None
    registered: set[str] = set()
    known = True
    first_key: dict[str, ast.expr] = {}
    for k, v in zip(lit.keys, lit.values) if lit else ():
        if not (isinstance(k, ast.Constant) and isinstance(k.value, str)):
            node = k if k is not None else v
            diags.append(Diagnostic(f.path, *f.pos(node), CODE_FUNCS_LITERAL,
                                    f'Funcs entry in {pkg.name} is not keyed by a string literal '
                                    '("Name": FuncEntry(fn=name, usage="..."))'))
            known = False
            continue
        key = k.value
        kat = f.pos(k)
        if key in first_key:
            fl, fc = f.pos(first_key[key])
            diags.append(Diagnostic(f.path, *kat, CODE_FUNCS_LITERAL,
                                    f"Funcs entry {key} is written again (first at {f.path}:{fl}:{fc}); "
                                    "a dict literal keeps only the last"))
        first_key.setdefault(key, k)
        registered.add(snake_name(key))
        fn, usage, why = _read_entry(v, f)
        if why:
            diags.append(Diagnostic(f.path, *kat, CODE_FUNCS_LITERAL, f"Funcs entry {key} {why}"))
            continue
        kind, why = _entry_kind(key, fn, f, pkg, tops)
        if why:
            diags.append(Diagnostic(f.path, *kat, CODE_FUNCS_ENTRY, f"Funcs entry {key} {why}"))
        bad = _usage_error(usage, kind)
        if bad:
            diags.append(Diagnostic(f.path, *kat, CODE_FUNCS_USAGE, f"Funcs entry {key} has an invalid Usage: {bad}"))
    return registered if known else None


def _read_entry(v: ast.expr, f: PyFile) -> tuple[ast.expr | None, str, str]:
    """(fn, usage, "") of FuncEntry(fn=..., usage="..."), else (None, "", why)."""
    if not (isinstance(v, ast.Call) and _is_tangine(v.func, f, "FuncEntry")):
        return None, "", "is not a FuncEntry call FuncEntry(fn=name, usage=...)"
    if v.args:
        return None, "", "is not a keyword FuncEntry call FuncEntry(fn=name, usage=...)"
    fn: ast.expr | None = None
    usage = ""
    for kw in v.keywords:
        if kw.arg == "fn":
            fn = kw.value
        elif kw.arg == "usage":
            if not (isinstance(kw.value, ast.Constant) and isinstance(kw.value.value, str)):
                return None, "", "has a usage that is not a string literal"
            usage = kw.value.value
        elif kw.arg is None:
            return None, "", "is not a keyword FuncEntry call FuncEntry(fn=name, usage=...)"
        else:
            return None, "", f"has the unknown field {kw.arg}; a FuncEntry has fn and usage"
    return fn, usage, ""


def _entry_kind(key: str, fn: ast.expr | None, f: PyFile, pkg: Package,
                tops: dict[str, TopFunc]) -> tuple[str, str]:
    if fn is None:
        return "", "has no fn"
    if not isinstance(fn, ast.Name):
        return "", "has an fn that is not the name of a function of this package"
    want = snake_name(key)
    if fn.id != want:
        return "", f"has fn {fn.id}; the function name must be {want}, the snake_case of the key"
    top = tops.get(fn.id)
    if top is None or not _from_package(fn.id, f, pkg):
        return "", f"has fn {fn.id}, which is not a function declared in this package"
    if fn.id.startswith("_"):
        return "", f"has fn {fn.id}, which is not public"
    if not top.kind:
        return "", f"has fn {fn.id}, which {top.reason}"
    return top.kind, ""


def _from_package(name: str, f: PyFile, pkg: Package) -> bool:
    """Whether name, as the Funcs file sees it, is this package's own: defined
    in the file, or imported from a module of the package."""
    for stmt in f.tree.body:
        if isinstance(stmt, (ast.FunctionDef, ast.AsyncFunctionDef)) and stmt.name == name:
            return True
        if isinstance(stmt, ast.ImportFrom) and any((a.asname or a.name) == name for a in stmt.names):
            if stmt.level == 1:
                return True
            if stmt.level == 0 and stmt.module:
                return stmt.module.rpartition(".")[0] == pkg.name or stmt.module == pkg.name
            return False
    return False  # not bound in the Funcs file, or bound some other way


def _usage_error(usage: str, kind: str) -> str:
    try:
        u = parse_usage(usage)
    except ValueError as e:
        return str(e)
    if kind == RULE and u.out:
        return "a rule has no out:"
    return ""
