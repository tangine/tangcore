//ff:func feature=tangdown type=analyzer control=sequence
//ff:what stringLiteral — returns the value of a Go string literal expression
package gen

import (
	goast "go/ast"
	"go/token"
	"strconv"
)

// stringLiteral returns the unquoted value of e when e is a string literal.
func stringLiteral(e goast.Expr) (string, bool) {
	lit, ok := e.(*goast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}
