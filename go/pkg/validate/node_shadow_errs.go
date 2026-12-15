//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what nodeShadowErrs — rejects node variables that shadow an identifier the case builder references later
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// nodeShadowErrs walks c's nodes backwards, accumulating the identifiers
// referenced after each node's declaration (later registrations, then every
// execution statement), and rejects a node whose variable would shadow one of
// them — the later reference would then hit the local *toulmin.Rule variable
// instead of the function, Spec, graph or package it meant.
func nodeShadowErrs(path string, c ast.Case, idx identIndex) []error {
	later := caseExecRefs(c)
	var errs []error
	for i := len(c.Nodes) - 1; i >= 0; i-- {
		n := c.Nodes[i]
		if v := goIdent(n.Name); later[v] && !builderOwnIdent(v) {
			err := errAt(path, orStmt(n.NameSpan, nodeAt(n)), diag.CodeNodeShadow, "case %q: node %q becomes Go variable %q, which shadows identifier %q used later in the generated case builder", c.Name, n.Name, v, v)
			errs = append([]error{err}, errs...)
		}
		for _, r := range nodeRegRefs(n, idx) {
			later[r] = true
		}
	}
	return errs
}
