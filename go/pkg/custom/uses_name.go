//ff:func feature=custom type=util control=iteration dimension=1
//ff:what usesName — 노드들 안에 그 이름의 식별자가 하나라도 있는지(빈 노드는 건너뜀)
package custom

import "go/ast"

// usesName reports whether an identifier called name appears in any of
// nodes. A missing node (an if without else) is skipped. Without go/types
// a shadowing variable of the same name counts too.
func usesName(nodes []ast.Node, name string) bool {
	found := false
	for _, n := range nodes {
		if n == nil {
			continue
		}
		ast.Inspect(n, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok && id.Name == name {
				found = true
			}
			return !found
		})
	}
	return found
}
