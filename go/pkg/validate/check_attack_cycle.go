//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkAttackCycle — validate default and opt-in attack graphs independently
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// Only explicitly enabled internal rebuttal cycles may pass.
func checkAttackCycle(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		edges := caseAttackEdges(c)
		lines := caseNodeLineIndex(c)
		if c.AllowCycles != nil {
			if invalid := checkExceptionCycles(doc.Path, c, edges); len(invalid) > 0 {
				errs = append(errs, invalid...)
			} else {
				errs = append(errs, checkCycleExit(doc.Path, c, edges)...)
			}
			continue
		}
		label := fmt.Sprintf("case %q: don't", c.Name)
		errs = append(errs, detectNameCycles(doc.Path, label, caseNodeNames(c), edges, func(name string) ast.Span { return lines[name] })...)
	}
	return errs
}
