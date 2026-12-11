//ff:func feature=custom type=util control=sequence
//ff:what paramGet — 식이 <p>.Get(...) 호출이고 p가 params의 이름인지
package custom

import "go/ast"

// paramGet reports whether e is the call <p>.Get(...) with p one of
// params.
func paramGet(e ast.Expr, params map[string]bool) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Get" {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && params[x.Name]
}
