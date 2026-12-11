//ff:func feature=custom type=util control=selection
//ff:what stubStmt — 문장 하나가 panic 호출이거나 0값만 돌려주는 return인지(stubBody가 본문의 유일한 문장에 쓴다)
package custom

import (
	"go/ast"
	"slices"
)

// stubStmt reports whether s, the only statement of a body, makes the
// body a stub: a panic call, or a return whose results are all zero
// values (zeroExpr; a bare return too).
func stubStmt(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.ExprStmt:
		return isPanicCall(s.X)
	case *ast.ReturnStmt:
		return !slices.ContainsFunc(s.Results, func(e ast.Expr) bool { return !zeroExpr(e) })
	}
	return false
}
