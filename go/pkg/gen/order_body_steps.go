//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what orderBodySteps — merges a body's is-required declarations and do statements into written order
package gen

import (
	"sort"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// orderBodySteps merges a body's is-required declarations and do statements
// into one step list in written order (by Line). The sort is stable and the
// requires come first, so on equal lines (a hand-built AST) a require precedes
// a do and each kind keeps its own order.
func orderBodySteps(reqs []ast.Require, execs []ast.Exec) []bodyStep {
	steps := make([]bodyStep, 0, len(reqs)+len(execs))
	for i := range reqs {
		steps = append(steps, bodyStep{Line: reqs[i].Line, Require: &reqs[i]})
	}
	for i := range execs {
		steps = append(steps, bodyStep{Line: execs[i].Line, Exec: &execs[i], DoIdx: i})
	}
	sort.SliceStable(steps, func(a, b int) bool { return steps[a].Line < steps[b].Line })
	return steps
}
