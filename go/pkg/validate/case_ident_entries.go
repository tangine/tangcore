//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what caseIdentEntries — the package-level identifiers gen emits per case (builder, graph var, Checking wrapper)
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// caseIdentEntries lists, for every case with a usable name, the three
// package-level identifiers gen emits for it: new<Case>Graph, <case>Graph and
// Checking<Case>.
func caseIdentEntries(doc *ast.Document) []goIdentEntry {
	var out []goIdentEntry
	for _, c := range doc.Cases {
		if isNameless(c.Name) {
			continue
		}
		owner := fmt.Sprintf("case %q", c.Name)
		exp := goIdentExported(c.Name)
		out = append(out,
			goIdentEntry{Ident: "new" + exp + "Graph", Owner: owner, At: orStmt(c.NameSpan, caseAt(c))},
			goIdentEntry{Ident: goIdent(c.Name) + "Graph", Owner: owner, At: orStmt(c.NameSpan, caseAt(c))},
			goIdentEntry{Ident: "Checking" + exp, Owner: owner, At: orStmt(c.NameSpan, caseAt(c))})
	}
	for _, s := range doc.Systems {
		out = append(out, goIdentEntry{Ident: "System" + goIdentExported(s.Name), Owner: fmt.Sprintf("system %q", s.Name), At: ast.Span{Line: s.Line}})
		out = append(out, goIdentEntry{Ident: "tangdownSystem_" + goIdent(doc.Subject) + "_" + goIdent(s.Name), Owner: fmt.Sprintf("system %q", s.Name), At: ast.Span{Line: s.Line}})
	}
	return out
}
