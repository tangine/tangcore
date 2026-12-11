"""Walk the checked folder: each folder holding .py files is one package."""
from __future__ import annotations

import keyword
import os
from dataclasses import dataclass, field

from .codes import CODE_FOLDER_NAME, CODE_READ
from .db import db_contract
from .diagnostic import Diagnostic
from .source import PyFile, parse_file

INTERFACE_FILE = "interface.yaml"  # tangostd package contract, read for TSV-013 (std only)
SKIPPED_DIRS = {"__pycache__"}


@dataclass
class Package:
    """The non-test .py files of one folder that parsed, in file-name order."""
    dir: str
    name: str  # dotted import name, e.g. tangostd.expression
    files: list[PyFile] = field(default_factory=list)


def is_test_file(name: str) -> bool:
    """Files pytest collects or configures (toulmin's Registry.check skips them too)."""
    return name.startswith("test_") or name == "conftest.py"


def package_name(dir: str) -> str:
    """Dotted import name of dir: its folder name, preceded by the names of the
    enclosing folders as long as each folder holds an __init__.py."""
    d = os.path.abspath(dir)
    parts = [os.path.basename(d)]
    while os.path.isfile(os.path.join(d, "__init__.py")):
        parent = os.path.dirname(d)
        if parent == d or not os.path.isfile(os.path.join(parent, "__init__.py")):
            break
        d = parent
        parts.append(os.path.basename(d))
    return ".".join(reversed(parts))


def is_identifier_folder(name: str) -> bool:
    return name.isidentifier() and not keyword.iskeyword(name)


def holds_python(dir: str) -> bool:
    """Whether dir or a folder under it (hidden ones aside) holds a .py file."""
    for d, dirs, files in os.walk(dir):
        dirs[:] = [x for x in dirs if not x.startswith(".")]
        if any(f.endswith(".py") for f in files):
            return True
    return False


def read_tree(root: str, std: bool) -> tuple[list[Package], list[Diagnostic]]:
    """Read root and every folder under it."""
    packages: list[Package] = []
    diags: list[Diagnostic] = []
    _read_dir(root, std, packages, diags)
    return packages, diags


def _read_dir(dir: str, std: bool, packages: list[Package], diags: list[Diagnostic]) -> None:
    try:
        with os.scandir(dir) as it:
            entries = sorted(it, key=lambda e: e.name)
    except OSError as e:
        diags.append(Diagnostic(dir, 0, 0, CODE_READ, e.strerror or str(e)))
        return
    py_files: list[str] = []
    for e in entries:
        name = e.name
        if name.startswith("."):
            continue
        try:
            is_dir = e.is_dir(follow_symlinks=False)
        except OSError:
            is_dir = False
        if is_dir:
            if name in SKIPPED_DIRS:
                continue
            if not is_identifier_folder(name):
                if holds_python(e.path):
                    diags.append(Diagnostic(e.path, 0, 0, CODE_FOLDER_NAME,
                                            f"folder name {name} is not a Python identifier, so its .py files cannot be imported as a package"))
                continue
            _read_dir(e.path, std, packages, diags)
        elif name.endswith(".py"):
            if not is_test_file(name):
                py_files.append(e.path)
        elif std and name == INTERFACE_FILE:
            diags.extend(db_contract(e.path))
    if not py_files:
        return
    pkg = Package(dir, package_name(dir))
    for p in py_files:
        f, ds = parse_file(p)
        diags.extend(ds)
        if f is not None:
            pkg.files.append(f)
    packages.append(pkg)
