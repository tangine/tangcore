//ff:func feature=tangdown type=analyzer control=sequence pattern=recursive
//ff:what usageString — evaluates a string literal or a + concatenation of string literals
package gen

import (
	goast "go/ast"
	"go/token"
)

// usageString evaluates e when it is a string literal or a `+` concatenation
// of string literals; anything else (a constant, a call) is unreadable.
func usageString(e goast.Expr) (string, bool) {
	bin, ok := e.(*goast.BinaryExpr)
	if !ok || bin.Op != token.ADD {
		return stringLiteral(e)
	}
	left, ok := usageString(bin.X)
	if !ok {
		return "", false
	}
	right, ok := usageString(bin.Y)
	return left + right, ok
}
