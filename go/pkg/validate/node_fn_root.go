//ff:func feature=tangdown type=util control=selection
//ff:what nodeFnRoot — the identifier gen's registration of a node passes as its rule function
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
)

// nodeFnRoot mirrors gen's nodeFn and returns the identifier the node's
// registration statement references: its `using` ref, its checking alias or
// local Checking<Case> wrapper, the `uses` ref of the same-named rule, or the
// node's own name as a local function.
func nodeFnRoot(n ast.Node, idx identIndex) string {
	switch {
	case n.Using != nil:
		return refRoot(*n.Using)
	case n.Checking != nil && n.Checking.Alias != "":
		return n.Checking.Alias
	case n.Checking != nil && idx.cases[n.Checking.Name]:
		return "Checking" + goIdentExported(n.Checking.Name)
	}
	if r, ok := idx.rules[n.Name]; ok && r.Using != nil {
		return refRoot(*r.Using)
	}
	return goIdent(n.Name)
}
