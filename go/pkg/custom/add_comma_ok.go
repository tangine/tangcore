//ff:func feature=custom type=util control=sequence
//ff:what addCommaOk — 왼쪽 둘·오른쪽 타입 단언 하나인 대입이면 그 단언을 safe에 넣는다
package custom

import "go/ast"

// addCommaOk adds to safe the type assertion rhs holds when an assignment
// with lhs names on the left has it as its only right side and lhs is 2:
// the comma-ok form.
func addCommaOk(safe map[*ast.TypeAssertExpr]bool, lhs int, rhs []ast.Expr) {
	if lhs != 2 || len(rhs) != 1 {
		return
	}
	if ta, ok := rhs[0].(*ast.TypeAssertExpr); ok {
		safe[ta] = true
	}
}
