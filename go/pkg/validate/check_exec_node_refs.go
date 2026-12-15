//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkExecNodeRefs — verifies do/undo/run "when" nodes are registered in the same case
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkExecNodeRefs verifies that every Exec's trigger Node names a node
// registered in the same case, for all of do/undo/run.
func checkExecNodeRefs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		nodes := caseNodeSet(c)
		for _, e := range c.Execs {
			if violates(check.CheckingUnknownreference, map[string]any{"known": nodes[e.Node]}) {
				errs = append(errs, errAt(doc.Path, execAt(e), diag.CodeCaseExec, "case %q: exec 'when' node %q is not a registered node", c.Name, e.Node))
			}
		}
	}
	return errs
}
