"""Static check of Python host functions (the Go package pkg/custom, ported)."""
from __future__ import annotations

import os

from .db import db_import_diags
from .diagnostic import Diagnostic, sort_diagnostics
from .io_rule import io_diags
from .package import check_package
from .scan import read_tree
from .target import is_std


def check_dir(path: str) -> list[Diagnostic]:
    """Every diagnostic of the folder path and the folders under it, sorted.
    tangostd (std) gets the database rules, other code (custom) the I/O rule."""
    std = is_std(os.path.abspath(path))
    packages, diags = read_tree(path, std)
    for pkg in packages:
        diags.extend(check_package(pkg))
        if not std:
            for f in pkg.files:
                diags.extend(io_diags(pkg.name, f))
    if std:
        diags.extend(db_import_diags(packages))
    return sort_diagnostics(diags)
