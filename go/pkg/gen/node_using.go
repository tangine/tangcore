//ff:func feature=tangdown type=codegen control=sequence
//ff:what nodeUsing — the using function Ref a case node registers (none when a checking clause resolves it)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// nodeUsing returns the using function Ref case node n registers, mirroring
// nodeFn's resolution order: the node's own using Ref; none when the node has
// a checking clause (it registers the checked case's wrapper — of this
// document, of another document of the same package, or alias-qualified of
// another package); otherwise the using Ref of the same-named tangdown:Rules
// entry, or nil (the node calls a same-package function of its own name).
func nodeUsing(gc *genContext, n ast.Node) *ast.Ref {
	if n.Using != nil {
		return n.Using
	}
	if n.Checking != nil {
		return nil
	}
	if rule, ok := gc.Rules[n.Name]; ok && rule.Using != nil {
		return rule.Using
	}
	return nil
}
