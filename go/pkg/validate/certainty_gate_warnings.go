//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what certaintyGateWarnings — warns about do statements whose certainty gate never passes or always passes
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// certaintyGateWarnings warns about every do statement — a case edge or a
// provides/internal-body do — whose `if <op> N% certain` gate is out of the reachable
// range (50%, 100%] of a firing do (gateWarning): a gate that can never pass
// makes the statement dead code, and one that always passes is a no-op the
// author probably did not mean.
func certaintyGateWarnings(doc *ast.Document) diag.List {
	var warnings diag.List
	for _, c := range doc.Cases {
		for _, e := range c.Execs {
			if w, ok := gateWarning(doc.Path, fmt.Sprintf("case %q", c.Name), e); ok {
				warnings = append(warnings, w)
			}
		}
	}
	for _, o := range bodyExecs(doc) {
		if w, ok := gateWarning(doc.Path, o.Owner, o.Exec); ok {
			warnings = append(warnings, w)
		}
	}
	return warnings
}
