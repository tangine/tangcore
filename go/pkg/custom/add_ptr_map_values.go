//ff:func feature=custom type=util control=iteration dimension=1
//ff:what addPtrMapValues — 왼쪽·오른쪽이 하나씩 짝인 대입에서 오른쪽이 포인터 값 맵이면 왼쪽 이름을 넣는다
package custom

import "go/ast"

// addPtrMapValues adds the name lhs[i] to names when rhs[i] makes a map
// with pointer values (ptrMapValue); sides of different lengths (a
// multi-value call) give nothing.
func addPtrMapValues(names map[string]bool, lhs, rhs []ast.Expr) {
	if len(lhs) != len(rhs) {
		return
	}
	for i, r := range rhs {
		if id, ok := lhs[i].(*ast.Ident); ok && ptrMapValue(r) {
			names[id.Name] = true
		}
	}
}
