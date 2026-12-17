//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkAttackCycle — rejects a circular don't/do-not defeat graph within a case
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// checkAttackCycle rejects a cyclic `don't <target> when <attacker>` defeat
// graph within a single case (node A attacking node B attacking ... node A).
func checkAttackCycle(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		edges := caseAttackEdges(c)
		lines := caseNodeLineIndex(c)
		if c.AllowCycles != nil {
			errs = append(errs, checkExceptionCycles(doc.Path, c, edges)...)
			continue
		}
		label := fmt.Sprintf("case %q: don't", c.Name)
		errs = append(errs, detectNameCycles(doc.Path, label, caseNodeNames(c), edges, func(name string) ast.Span { return lines[name] })...)
	}
	return errs
}
