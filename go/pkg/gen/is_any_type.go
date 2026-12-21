//ff:func feature=tangdown type=analyzer control=sequence
//ff:what isAnyType — reports whether a type expression is any or the empty interface
package gen

import goast "go/ast"

// isAnyType reports whether e is `any` or `interface{}`.
func isAnyType(e goast.Expr) bool {
	if it, ok := e.(*goast.InterfaceType); ok {
		return len(it.Methods.List) == 0
	}
	return isIdent(e, "any")
}
