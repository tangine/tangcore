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
		var invalid []error
		if c.AllowCycles != nil {
			invalid = checkExceptionCycles(doc.Path, c, edges)
		} else {
			lines := caseNodeLineIndex(c)
			label := fmt.Sprintf("case %q: don't", c.Name)
			for _, edge := range c.Attacks {
				if edge.Support {
					label = fmt.Sprintf("case %q: support/attack", c.Name)
					break
				}
			}
			invalid = detectNameCycles(doc.Path, label, caseNodeNames(c), edges, func(name string) ast.Span { return lines[name] })
		}
		if len(invalid) == 0 {
			invalid = checkCycleExit(doc.Path, c, edges)
		}
		errs = append(errs, invalid...)
	}
	return errs
}
