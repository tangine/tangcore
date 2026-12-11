//ff:func feature=custom type=util control=sequence
//ff:what calledSels — 본문에서 호출되는 선택자(x.M(...)의 x.M)들: 필드 읽기와 메서드 호출을 가르려고
package custom

import "go/ast"

// calledSels returns the selectors body calls (the x.M of x.M(...)), so
// a field read can be told from a method call (TSV-019, TSV-020).
func calledSels(body *ast.BlockStmt) map[*ast.SelectorExpr]bool {
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				called[sel] = true
			}
		}
		return true
	})
	return called
}
