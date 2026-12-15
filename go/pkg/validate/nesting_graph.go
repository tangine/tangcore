//ff:func feature=tango type=validator control=sequence
//ff:what nestingGraph — TGV-020 nesting depth as a toulmin graph: too deep, except an array element object
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func nestingGraph(f nestingFact) bool {
	return violates(check.CheckingExcessivedepth, map[string]any{"depth": f.Depth, "arrayParent": f.Parent == ast.ArrayArg, "object": f.Kind == ast.ObjectArg})
}
