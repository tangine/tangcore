//ff:func feature=tangdown type=validator control=sequence
//ff:what nestingGraph — TGV-020 nesting depth as a tangine graph: too deep, except an array element object
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func nestingGraph(f nestingFact) bool {
	return violates(check.CheckingExcessivedepth, map[string]any{"depth": f.Depth, "arrayParent": f.Parent == ast.ArrayArg, "object": f.Kind == ast.ObjectArg})
}
