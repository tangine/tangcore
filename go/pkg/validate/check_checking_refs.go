//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkCheckingRefs — verifies checking clause targets name an existing case
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkCheckingRefs verifies that every node's `checking <case>` clause
// names a case that exists in the document.
func checkCheckingRefs(doc *ast.Document, pkgCases map[string]bool) []error {
	cases := knownCases(doc, pkgCases)
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Checking == nil {
				continue
			}
			if violates(check.CheckingUnresolvedtarget, map[string]any{"alias": n.Checking.Alias, "known": cases[n.Checking.Name]}) {
				errs = append(errs, errAt(doc.Path, orStmt(n.Checking.Span, nodeAt(n)), diag.CodeMissingCase, "case %q: node %q checking target case %q does not exist", c.Name, n.Name, n.Checking.Name))
			}
		}
	}
	return errs
}
