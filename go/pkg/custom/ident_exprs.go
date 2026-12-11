//ff:func feature=custom type=util control=iteration dimension=1
//ff:what identExprs — 이름 목록을 식 목록으로(var 선언의 이름을 대입의 왼쪽처럼 보려고)
package custom

import "go/ast"

// identExprs returns names as expressions, so a var declaration's names
// can be read like the left side of an assignment.
func identExprs(names []*ast.Ident) []ast.Expr {
	out := make([]ast.Expr, 0, len(names))
	for _, n := range names {
		out = append(out, n)
	}
	return out
}
