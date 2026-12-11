//ff:func feature=custom type=util control=sequence
//ff:what commaOkAsserts — 본문에서 comma-ok 꼴(x, ok := v.(T), var x, ok = v.(T))로 쓴 타입 단언들
package custom

import "go/ast"

// commaOkAsserts returns the type assertions body writes in the comma-ok
// form, the single right side of an assignment or var declaration with
// two names on the left: they do not panic (TSV-016).
func commaOkAsserts(body *ast.BlockStmt) map[*ast.TypeAssertExpr]bool {
	safe := map[*ast.TypeAssertExpr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			addCommaOk(safe, len(n.Lhs), n.Rhs)
		case *ast.ValueSpec:
			addCommaOk(safe, len(n.Names), n.Values)
		}
		return true
	})
	return safe
}
