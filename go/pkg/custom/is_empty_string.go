//ff:func feature=custom type=util control=sequence
//ff:what isEmptyString — 식이 빈 문자열 리터럴("" 또는 ``)인지
package custom

import (
	"go/ast"
	"go/token"
)

// isEmptyString reports whether e is an empty string literal, interpreted
// or raw.
func isEmptyString(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING && (lit.Value == `""` || lit.Value == "``")
}
