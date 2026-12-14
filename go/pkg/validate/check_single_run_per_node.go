//ff:func feature=tango type=validator control=iteration dimension=2 pattern=error-collection
//ff:what checkSingleRunPerNode — rejects a node carrying more than one run edge
package validate

import (
	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
	"github.com/toulminhq/tangostd/go/expression"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// checkSingleRunPerNode rejects a second `run <case> when <node>` on the same
// node: the engine attaches one RunGraph per node (TANGEUL.en.md,
// implementation note "current engine constraint"), so gen cannot emit it.
// Split the trigger node to fan out.
func checkSingleRunPerNode(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		first := make(map[string]string)
		for _, e := range c.Execs {
			if e.Kind != ast.RunExec {
				continue
			}
			seen, _ := expression.HasKey(nil, toulmin.Backing{
				toulmin.InSpec{Name: "value", Value: first},
				toulmin.InSpec{Name: "key", Value: e.Node},
			})
			if seen > 0 {
				prev := first[e.Node]
				errs = append(errs, errAt(doc.Path, execAt(e), diag.CodeCaseExec, "case %q: node %q already runs case %q; a node can run at most one case (split the trigger node to also run %q)", c.Name, e.Node, prev, e.Case))
				continue
			}
			first[e.Node] = e.Case
		}
	}
	return errs
}
