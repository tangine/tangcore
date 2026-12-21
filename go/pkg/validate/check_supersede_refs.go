//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkSupersedeRefs — verifies supersede superseder and superseded name registered nodes
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkSupersedeRefs verifies that every Supersede's Superseder and
// Superseded name a node registered in the same case.
func checkSupersedeRefs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		nodes := caseNodeSet(c)
		for _, s := range c.Supersedes {
			if violates(check.CheckingUnknownreference, map[string]any{"known": nodes[s.Superseder]}) {
				errs = append(errs, errAt(doc.Path, orStmt(s.SupersederSpan, supersedeAt(s)), diag.CodeEdgeNode, "case %q: supersedes superseder %q is not a registered node", c.Name, s.Superseder))
			}
			if violates(check.CheckingUnknownreference, map[string]any{"known": nodes[s.Superseded]}) {
				errs = append(errs, errAt(doc.Path, orStmt(s.SupersededSpan, supersedeAt(s)), diag.CodeEdgeNode, "case %q: supersedes target %q is not a registered node", c.Name, s.Superseded))
			}
		}
	}
	return errs
}
