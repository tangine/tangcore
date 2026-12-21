//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what seeImportEntries — the package-scope import identifier of every See alias, owned by the alias
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// seeImportEntries lists the import name gen binds for every tangdown:See alias
// (importName), owned by `See alias "<alias>"` at the declaration line, so a
// See import that collides with a fixed import, with another See import
// (alias `error` becomes errorpkg) or with a generated identifier is reported.
func seeImportEntries(doc *ast.Document) []goIdentEntry {
	out := make([]goIdentEntry, len(doc.Sees))
	for i, s := range doc.Sees {
		out[i] = goIdentEntry{Ident: importName(s.Alias), Owner: fmt.Sprintf("See alias %q", s.Alias), At: orStmt(s.AliasSpan, seeAt(s))}
	}
	return out
}
