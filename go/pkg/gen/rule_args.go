//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what ruleArgs — the `{…}` rule arguments a case node registers: its own, then its tango:Rules entry's
package gen

import (
	"slices"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// ruleArgs returns the `{…}` arguments registered on case node n: the node's
// own Args in source order, then those of the same-named tango:Rules entry
// (gc.Rules) whose name the node did not already give — the node's value wins,
// so the specs never carry one input name twice.
func ruleArgs(gc *genContext, n ast.Node) []ast.DoArg {
	rule, ok := gc.Rules[n.Name]
	if !ok {
		return n.Args
	}
	args := slices.Clone(n.Args)
	for _, a := range rule.Args {
		if !slices.ContainsFunc(args, func(x ast.DoArg) bool { return x.Name == a.Name }) {
			args = append(args, a)
		}
	}
	return args
}
