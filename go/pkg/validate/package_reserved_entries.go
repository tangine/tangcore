//ff:func feature=tangdown type=validator control=sequence
//ff:what packageReservedEntries — identifiers a generated file's package scope already uses (keywords, predeclared, imports, helpers)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
)

// packageReservedEntries lists every identifier a tangdown name must not turn
// into at the generated file's package scope: Go keywords, the predeclared
// identifiers generated code itself relies on (shadowing them breaks its
// signatures and helpers), the fixed import names gen binds for doc, gen's
// shared tangdown* helper functions, and then every See alias's import name
// (seeImportEntries — not reserved, so its own collisions are reported too).
func packageReservedEntries(doc *ast.Document) []goIdentEntry {
	predeclared := []string{"any", "append", "bool", "error", "false", "float64", "int", "len", "nil", "panic", "string", "true"}
	out := reservedEntries("Go keyword", goKeywords())
	out = append(out, reservedEntries("predeclared identifier", predeclared)...)
	out = append(out, reservedEntries("import", fixedImportNames(doc))...)
	out = append(out, reservedEntries("generated helper", helperNames())...)
	return append(out, seeImportEntries(doc)...)
}
