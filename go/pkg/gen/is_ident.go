//ff:func feature=tangdown type=analyzer control=sequence
//ff:what isIdent — reports whether an expression is the plain identifier name
package gen

import goast "go/ast"

// isIdent reports whether e is the unqualified identifier name.
func isIdent(e goast.Expr, name string) bool {
	id, ok := e.(*goast.Ident)
	return ok && id.Name == name
}
