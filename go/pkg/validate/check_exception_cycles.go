//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkExceptionCycles — only rebuttals may form cycles within an opted-in case
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// Starting a search at each exception catches cycles even when a different
// DFS root would report only a back-edge through ordinary rebuttals.
func checkExceptionCycles(path string, c ast.Case, edges map[string][]string) []error {
	var errs []error
	for _, node := range c.Nodes {
		if node.Role != ast.ExceptRule {
			continue
		}
		if exceptionReachesSelf(node.Name, edges) {
			errs = append(errs, errAt(path, orStmt(node.NameSpan, nodeAt(node)), diag.CodeCycle, "case %q: exception %q participates in an attack cycle", c.Name, node.Name))
		}
	}
	return errs
}
