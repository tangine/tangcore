//ff:func feature=custom type=util control=sequence
//ff:what ptrMapType — 타입 식이 값이 포인터인 맵(map[K]*V)인지
package custom

import "go/ast"

// ptrMapType reports whether t is a map type whose value type is a
// pointer (map[K]*V).
func ptrMapType(t ast.Expr) bool {
	m, ok := t.(*ast.MapType)
	if !ok {
		return false
	}
	_, ok = m.Value.(*ast.StarExpr)
	return ok
}
