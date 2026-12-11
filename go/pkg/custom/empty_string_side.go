//ff:func feature=custom type=util control=selection
//ff:what emptyStringSide — x == ""·x != ""(어느 쪽이든)이면 x의 열쇠(exprKey), 아니면 ""
package custom

import (
	"go/ast"
	"go/token"
)

// emptyStringSide returns the key of x when e compares x with the empty
// string by == or != (either side), and "" otherwise.
func emptyStringSide(e *ast.BinaryExpr) string {
	switch {
	case e.Op != token.EQL && e.Op != token.NEQ:
		return ""
	case isEmptyString(e.Y):
		return exprKey(e.X)
	case isEmptyString(e.X):
		return exprKey(e.Y)
	}
	return ""
}
