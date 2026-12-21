"""custom only: no I/O (TSV-011).

Python counterparts of Go's ioImports (database, network, process and file
libraries, each with its submodules) and of the os file functions."""
from __future__ import annotations

import ast
import json

from .codes import CODE_IO
from .db import DB_MODULES, under
from .diagnostic import Diagnostic
from .source import PyFile

IO_MODULES = DB_MODULES + [
    # network
    "socket", "ssl", "socketserver", "http.client", "http.server", "urllib.request",
    "urllib3", "requests", "httpx", "aiohttp", "smtplib", "ftplib", "poplib", "imaplib",
    "xmlrpc", "grpc",
    # process
    "subprocess", "multiprocessing",
    # files
    "shutil", "tempfile", "glob", "fileinput",
    # caches and cloud services
    "redis", "boto3", "botocore", "aioboto3",
]

_OS_FILE = [
    "open", "fdopen", "remove", "unlink", "rmdir", "removedirs", "rename", "renames", "replace",
    "mkdir", "makedirs", "listdir", "scandir", "walk", "fwalk", "stat", "lstat", "chdir",
    "chmod", "chown", "lchown", "symlink", "link", "readlink", "truncate", "mkfifo", "mknod",
]
_OS_PROCESS = [
    "system", "popen", "startfile", "fork", "forkpty", "kill", "posix_spawn", "posix_spawnp",
    "execl", "execle", "execlp", "execlpe", "execv", "execve", "execvp", "execvpe",
    "spawnl", "spawnle", "spawnlp", "spawnlpe", "spawnv", "spawnve", "spawnvp", "spawnvpe",
]
_OS_PATH = [
    "exists", "lexists", "isfile", "isdir", "islink", "ismount", "getsize",
    "getmtime", "getatime", "getctime", "samefile",
]

# Functions and classes that touch files or processes when called.
IO_CALLS = (
    {"os." + n for n in _OS_FILE + _OS_PROCESS}
    | {"os.path." + n for n in _OS_PATH}
    | {"io.open", "io.open_code", "io.FileIO",
       "pathlib.Path", "pathlib.PosixPath", "pathlib.WindowsPath", "builtins.open"}
)
# Modules whose `import *` would make those calls unqualified.
STAR_GUARDED = {"os", "os.path", "io", "pathlib", "builtins"}

IO_ROUTE = ("a custom function only computes on the values it receives: read and write the database "
            "through a model, call an external API through a yongl import client, and use files, "
            "sessions, caches and the like through tangstd functions, all called from TANGDOWN")


def is_io_import(module: str) -> bool:
    return under(module, IO_MODULES)


def _top_level_names(tree: ast.Module) -> set[str]:
    names: set[str] = set()
    for node in tree.body:
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            names.add(node.name)
        elif isinstance(node, ast.Assign):
            names.update(t.id for t in node.targets if isinstance(t, ast.Name))
        elif isinstance(node, ast.AnnAssign) and isinstance(node.target, ast.Name):
            names.add(node.target.id)
    return names


def io_diags(pkg: str, f: PyFile) -> list[Diagnostic]:
    diags = []

    def report(line: int, col: int, message: str) -> None:
        diags.append(Diagnostic(f.path, line, col, CODE_IO, f"{pkg} {message}; {IO_ROUTE}"))

    own = _top_level_names(f.tree)
    for node in ast.walk(f.tree):
        if isinstance(node, ast.Import):
            for a in node.names:
                if is_io_import(a.name):
                    report(a.lineno, a.col_offset + 1,
                           f"imports {json.dumps(a.name, ensure_ascii=False)}, which does database, network, process or file I/O")
        elif isinstance(node, ast.ImportFrom) and node.level == 0 and node.module:
            line, col = f.module_pos(node)
            if is_io_import(node.module):
                report(line, col, f"imports {json.dumps(node.module, ensure_ascii=False)}, which does database, network, process or file I/O")
                continue
            for a in node.names:
                sub = node.module + "." + a.name
                if a.name == "*" and node.module in STAR_GUARDED:
                    report(line, col, f"imports * from {json.dumps(node.module, ensure_ascii=False)}, so its file functions would be "
                                      f"called unqualified; import {node.module} by name")
                elif a.name != "*" and is_io_import(sub):
                    report(a.lineno, a.col_offset + 1,
                           f"imports {json.dumps(sub, ensure_ascii=False)}, which does database, network, process or file I/O")
        elif isinstance(node, ast.Call):
            name = f.resolve(node.func)
            if name is None and isinstance(node.func, ast.Name) and node.func.id == "open" and "open" not in own:
                name = "builtins.open"
            if name in IO_CALLS:
                shown = name.removeprefix("builtins.")
                report(node.func.lineno, node.func.col_offset + 1, f"calls {shown}, which does file or process I/O")
    return diags
