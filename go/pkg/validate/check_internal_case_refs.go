//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkInternalCaseRefs — verifies an Internal entry's until case and do condition cases exist
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkInternalCaseRefs verifies that every case named by a tangdown:Internal
// entry — its `until` clause and each body do statement's condition — exists
// in the document. An unconditional do (empty condition) names no case; a
// condition case of another TANGDOWN package (`alias`.`case`) is checked by the
// package check (doCondAliasErr).
// Legacy run/check statements are rejected as a whole by checkEndpointExecs,
// so their targets are not checked here.
func checkInternalCaseRefs(doc *ast.Document, pkgCases map[string]bool) []error {
	cases := knownCases(doc, pkgCases)
	var errs []error
	for _, in := range doc.Internals {
		if in.Until != "" && !cases[in.Until] {
			errs = append(errs, errAt(doc.Path, internalAt(in), diag.CodeMissingCase, "tangdown:Internal: until case %q does not exist", in.Until))
		}
		for _, e := range in.Execs {
			if violates(check.CheckingMissinglocalcase, map[string]any{"name": e.Node, "alias": e.NodeAlias, "known": cases[e.Node]}) {
				errs = append(errs, errAt(doc.Path, orStmt(e.CondSpan, execAt(e)), diag.CodeMissingCase, "%s: do condition case %q does not exist", internalOwner(in), e.Node))
			}
		}
	}
	return errs
}
