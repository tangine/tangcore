"""Diagnostic codes this checker reports.

The single source of the TS codes (summary, explanation, examples, fixes) is
the Go package's `go/pkg/custom/codes.yaml`; it is not copied here. These are
only the code strings, named after the `name:` of each entry
(CodeRead -> CODE_READ). tests/test_codes.py checks every one against that
file: the code exists, is not retired and has the same name.

Codes of codes.yaml that are not here are not reported in Python; the README
says why for each.
"""

CODE_READ = "TSP-001"            # a folder or a file cannot be read
CODE_SYNTAX = "TSP-002"          # Python syntax error (ast.parse)
CODE_FOLDER_NAME = "TSP-006"     # folder name is not a Python identifier
CODE_DUPLICATE = "TSV-006"       # module-level name bound twice in one module; a second Funcs in a package
CODE_FUNCS_LITERAL = "TSV-007"   # Funcs is not a readable Registry({...}) literal
CODE_FUNCS_ENTRY = "TSV-008"     # Funcs entry is not a public rule or do function of the package
CODE_FUNCS_USAGE = "TSV-009"     # Funcs entry Usage invalid (toulmin.parse_usage, rule with out:)
CODE_UNREGISTERED = "TSV-010"    # public rule or do function missing from Funcs
CODE_IO = "TSV-011"              # custom code does I/O
CODE_DB_IMPORT = "TSV-012"       # tangostd code imports a SQL database module
CODE_DB_CONTRACT = "TSV-013"     # tangostd interface.yaml declares a database contract

ALL = {
    "CODE_READ": CODE_READ,
    "CODE_SYNTAX": CODE_SYNTAX,
    "CODE_FOLDER_NAME": CODE_FOLDER_NAME,
    "CODE_DUPLICATE": CODE_DUPLICATE,
    "CODE_FUNCS_LITERAL": CODE_FUNCS_LITERAL,
    "CODE_FUNCS_ENTRY": CODE_FUNCS_ENTRY,
    "CODE_FUNCS_USAGE": CODE_FUNCS_USAGE,
    "CODE_UNREGISTERED": CODE_UNREGISTERED,
    "CODE_IO": CODE_IO,
    "CODE_DB_IMPORT": CODE_DB_IMPORT,
    "CODE_DB_CONTRACT": CODE_DB_CONTRACT,
}
