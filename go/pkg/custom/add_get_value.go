//ff:func feature=custom type=util control=sequence
//ff:what addGetValue — 대입 하나가 p.Get(...)(p는 Context·Backing 매개변수)을 받으면 첫 왼쪽 이름을 vals에 넣는다
package custom

import "go/ast"

// addGetValue adds to vals the first name of lhs when rhs is the single
// call <p>.Get(...), p one of params, and that name is not blank.
func addGetValue(vals, params map[string]bool, lhs, rhs []ast.Expr) {
	if len(lhs) == 0 || len(rhs) != 1 || !paramGet(rhs[0], params) {
		return
	}
	if id, ok := lhs[0].(*ast.Ident); ok && id.Name != "_" {
		vals[id.Name] = true
	}
}
