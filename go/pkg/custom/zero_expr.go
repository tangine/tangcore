//ff:func feature=custom type=util control=selection
//ff:what zeroExpr — 식이 0값인지: nil·false, 0·0.0·빈 문자열 리터럴, 원소 없는 복합 리터럴
package custom

import "go/ast"

// zeroExpr reports whether e is written as a zero value: nil or false,
// a zero number or empty string literal (zeroLiterals), or a composite
// literal without elements (T{}).
func zeroExpr(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name == "nil" || e.Name == "false"
	case *ast.BasicLit:
		return zeroLiterals[e.Value]
	case *ast.CompositeLit:
		return len(e.Elts) == 0
	}
	return false
}
