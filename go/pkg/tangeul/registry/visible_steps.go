//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what visibleSteps — hide outputs of sibling and inner scopes while retaining source step numbers
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"slices"
)

func visibleSteps(steps []bodyStep, scope []ast.Iteration) []bodyStep {
	out := slices.Clone(steps)
	for i, s := range out {
		if s.Exec == nil {
			continue
		}
		path := s.Exec.Each
		if len(path) > len(scope) || !slices.Equal(path, scope[:len(path)]) {
			out[i].Exec = &ast.Exec{}
		}
	}
	return out
}
