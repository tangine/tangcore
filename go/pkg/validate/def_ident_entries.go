//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what defIdentEntries — the package-level identifiers gen emits per Definition
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// defIdentEntries lists the package-level identifiers gen emits for each
// usable Definition: its defIdent, plus the bare const when a const also
// carries a SpecRef (const <name> and var <name>Spec).
func defIdentEntries(doc *ast.Document) []goIdentEntry {
	var out []goIdentEntry
	for _, d := range doc.Defs {
		if isNameless(d.Name) {
			continue
		}
		owner := fmt.Sprintf("definition %q", d.Name)
		out = append(out, goIdentEntry{Ident: defIdent(d), Owner: owner, At: orStmt(d.NameSpan, defAt(d))})
		if d.Kind == ast.ConstDef && d.SpecRef != nil {
			out = append(out, goIdentEntry{Ident: goIdent(d.Name), Owner: owner, At: orStmt(d.NameSpan, defAt(d))})
		}
	}
	return out
}
