//ff:func feature=custom type=util control=sequence
//ff:what addPtrMaps — 노드 안에서 포인터 값 맵을 선언하거나 대입한 이름(var m map[K]*V, m := make(map[K]*V), m := map[K]*V{...})을 넣는다
package custom

import "go/ast"

// addPtrMaps adds to names every variable n declares with a pointer-value
// map type or assigns such a map: var m map[K]*V, var m = map[K]*V{},
// m := make(map[K]*V) and m := map[K]*V{...} (ptrMapValue).
func addPtrMaps(names map[string]bool, n ast.Node) {
	ast.Inspect(n, func(m ast.Node) bool {
		switch m := m.(type) {
		case *ast.ValueSpec:
			if ptrMapType(m.Type) {
				addNames(names, m.Names)
			}
			addPtrMapValues(names, identExprs(m.Names), m.Values)
		case *ast.AssignStmt:
			addPtrMapValues(names, m.Lhs, m.Rhs)
		}
		return true
	})
}
