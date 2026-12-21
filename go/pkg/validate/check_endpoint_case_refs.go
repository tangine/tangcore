//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkEndpointCaseRefs — verifies provides do condition cases name existing cases
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkEndpointCaseRefs verifies that every do statement's condition case in a
// tangdown:Provides endpoint body exists in the document. An unconditional do
// (empty condition) names no case; a condition case of another TANGDOWN package
// (`alias`.`case`) is checked by the package check (doCondAliasErr). Legacy
// run/check statements are rejected as a whole by checkEndpointExecs, so their
// targets are not checked here.
func checkEndpointCaseRefs(doc *ast.Document, pkgCases map[string]bool) []error {
	cases := knownCases(doc, pkgCases)
	var errs []error
	for _, ep := range doc.Provides {
		for _, e := range ep.Execs {
			if violates(check.CheckingMissinglocalcase, map[string]any{"name": e.Node, "alias": e.NodeAlias, "known": cases[e.Node]}) {
				errs = append(errs, errAt(doc.Path, orStmt(e.CondSpan, execAt(e)), diag.CodeMissingCase, "provides %q: do condition case %q does not exist", ep.Name, e.Node))
			}
		}
	}
	return errs
}
