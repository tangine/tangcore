//ff:func feature=tangdown type=validator control=iteration dimension=2 pattern=error-collection
//ff:what checkCaseLocalIdents — rejects node names whose generated local variables collide, hit reserved names, or shadow later references
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkCaseLocalIdents predicts the local variables gen declares in each
// case builder (g, then one per node) and rejects two nodes becoming the same
// variable, a node becoming a Go keyword or one of the builder's own names
// (g, tangine, tangdown), and a node variable shadowing an identifier a later
// statement of the builder references.
func checkCaseLocalIdents(doc *ast.Document, pkgCases map[string]bool) []error {
	idx := newIdentIndex(doc, pkgCases)
	var errs []error
	for _, c := range doc.Cases {
		entries := reservedEntries("Go keyword", goKeywords())
		entries = append(entries, reservedEntries("generated name", []string{"g", "tangine", "tangdown"})...)
		for _, n := range c.Nodes {
			if !isNameless(n.Name) {
				entries = append(entries, goIdentEntry{Ident: goIdent(n.Name), Owner: fmt.Sprintf("node %q", n.Name), At: orStmt(n.NameSpan, nodeAt(n))})
			}
		}
		errs = append(errs, reportIdentCollisions(doc.Path, fmt.Sprintf("case %q: ", c.Name), entries)...)
		errs = append(errs, nodeShadowErrs(doc.Path, c, idx)...)
	}
	return errs
}
