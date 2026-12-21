//ff:func feature=tangdown type=codegen control=sequence
//ff:what checkEndpointDos — reject a provides body with do statements, whose generated structure is not decided yet
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkEndpointDos returns an error when ep's body holds do statements. A
// provides body runs its steps in order, and how gen lowers it (one endpoint =
// one do func, one case = one rule func) is not decided yet, so gen stops
// explicitly instead of dropping the steps.
func checkEndpointDos(ep ast.Endpoint) error {
	if len(ep.Execs) == 0 {
		return nil
	}
	return fmt.Errorf("gen: provides %q line %d: do statements in a provides body are not supported yet (the generated endpoint structure is not decided)",
		ep.Name, ep.Execs[0].Line)
}
