//ff:func feature=custom type=util control=selection
//ff:what ptrMapValue — 식이 포인터 값 맵을 만드는지(map[K]*V{...} 또는 make(map[K]*V, ...))
package custom

import "go/ast"

// ptrMapValue reports whether e makes a map with pointer values: the
// literal map[K]*V{...} or make(map[K]*V, ...).
func ptrMapValue(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.CompositeLit:
		return ptrMapType(e.Type)
	case *ast.CallExpr:
		id, ok := e.Fun.(*ast.Ident)
		return ok && id.Name == "make" && len(e.Args) > 0 && ptrMapType(e.Args[0])
	}
	return false
}
