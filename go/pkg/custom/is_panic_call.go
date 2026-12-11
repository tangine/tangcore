//ff:func feature=custom type=util control=sequence
//ff:what isPanicCall — 식이 내장 panic 호출(panic(...))인지
package custom

import "go/ast"

// isPanicCall reports whether e calls the builtin panic. Without go/types
// a local function named panic is not told apart.
func isPanicCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "panic"
}
