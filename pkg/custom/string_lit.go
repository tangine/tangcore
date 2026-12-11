//ff:func feature=custom type=util control=sequence
//ff:what stringLit — 식이 문자열 리터럴(raw·interpreted)이면 따옴표를 벗긴 값
package custom

import (
	"go/ast"
	"go/token"
	"strconv"
)

// stringLit returns the value of e when it is a string literal, raw or
// interpreted, without its quotes. Anything else (a constant, a
// concatenation, a call) is not read.
func stringLit(e ast.Expr) (string, bool) {
	lit, _ := e.(*ast.BasicLit)
	if lit == nil || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}
