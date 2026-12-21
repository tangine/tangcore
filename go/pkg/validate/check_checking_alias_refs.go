//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkCheckingAliasRefs — verifies a node's checking-clause package alias is declared in See
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkCheckingAliasRefs verifies that every node's `checking <alias>.<case>`
// package alias was declared in the document's tangdown:See section.
func checkCheckingAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Checking == nil || n.Checking.Alias == "" {
				continue
			}
			if !aliasDeclared(aliases, n.Checking.Alias) {
				errs = append(errs, errAt(doc.Path, orStmt(n.Checking.Span, nodeAt(n)), diag.CodeUndeclaredAlias, "case %q: node %q checks undeclared package alias %q", c.Name, n.Name, n.Checking.Alias))
			}
		}
	}
	return errs
}
