//ff:func feature=custom type=util control=sequence
//ff:what lenArg — len(x) 호출이면 x의 열쇠(exprKey), 아니면 ""
package custom

import "go/ast"

// lenArg returns the key of x when call is len(x), and "" otherwise.
func lenArg(call *ast.CallExpr) string {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != "len" || len(call.Args) != 1 {
		return ""
	}
	return exprKey(call.Args[0])
}
