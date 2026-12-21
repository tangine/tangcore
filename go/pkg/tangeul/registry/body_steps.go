//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what bodySteps — a body's required lines and do statements in run order (source line)
package registry

import (
	"sort"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// bodySteps merges reqs and execs into the order the body runs them: the
// source line (the AST keeps the two apart; gen orders them the same way).
// The sort is stable, so items without a line keep requires before do
// statements, each in source order.
func bodySteps(reqs []ast.Require, execs []ast.Exec) []bodyStep {
	steps := make([]bodyStep, 0, len(reqs)+len(execs))
	for i := range reqs {
		steps = append(steps, bodyStep{Line: reqs[i].Line, Require: &reqs[i]})
	}
	for i := range execs {
		steps = append(steps, bodyStep{Line: execs[i].Line, Exec: &execs[i]})
	}
	sort.SliceStable(steps, func(a, b int) bool { return steps[a].Line < steps[b].Line })
	return steps
}
