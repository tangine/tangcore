//ff:func feature=tangdown type=analyzer control=sequence
//ff:what isNamedType — reports whether a type expression is name, plain or package-qualified
package gen

import goast "go/ast"

// isNamedType reports whether e is the type name, either unqualified or
// qualified by any package (pkg.name).
func isNamedType(e goast.Expr, name string) bool {
	if sel, ok := e.(*goast.SelectorExpr); ok {
		return sel.Sel.Name == name
	}
	return isIdent(e, name)
}
