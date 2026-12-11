"""Which rules apply: the tangostd package (std) or user code (custom).

The marker is the nearest pyproject.toml at or above the checked folder: its
[project] name, normalized as in PEP 503, is "tangostd" for std. No
pyproject.toml, an unreadable one or another name means custom (Go reads the
module of the nearest go.mod the same way)."""
from __future__ import annotations

import os
import re
import tomllib

MANIFEST = "pyproject.toml"
STD_NAME = "tangostd"


def find_manifest(path: str) -> str | None:
    """The nearest pyproject.toml at or above path (an absolute folder)."""
    d = path
    while True:
        p = os.path.join(d, MANIFEST)
        if os.path.isfile(p):
            return p
        parent = os.path.dirname(d)
        if parent == d:
            return None
        d = parent


def project_name(manifest: str) -> str:
    """[project] name of manifest, "" when it cannot be read."""
    try:
        with open(manifest, "rb") as f:
            data = tomllib.load(f)
    except (OSError, tomllib.TOMLDecodeError):
        return ""
    project = data.get("project")
    name = project.get("name") if isinstance(project, dict) else None
    return name if isinstance(name, str) else ""


def is_std(path: str) -> bool:
    """Whether the folder path (absolute) belongs to the tangostd project."""
    manifest = find_manifest(path)
    if manifest is None:
        return False
    return re.sub(r"[-_.]+", "-", project_name(manifest)).lower() == STD_NAME
