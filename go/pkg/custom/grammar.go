package custom

import _ "embed"

// Grammar is the grammar of the user Go code under specs/internal
// (GRAMMAR.md, Korean): placement, Go packages, the Funcs registry and
// the rule and do signatures, what is checked and common mistakes. Its ok examples are
// parsed by the package tests.
//
//go:embed GRAMMAR.md
var Grammar string
