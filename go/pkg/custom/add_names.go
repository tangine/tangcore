//ff:func feature=custom type=util control=iteration dimension=1
//ff:what addNames — 이름 목록을 집합에 넣는다
package custom

import "go/ast"

// addNames adds every name of ids to names.
func addNames(names map[string]bool, ids []*ast.Ident) {
	for _, id := range ids {
		names[id.Name] = true
	}
}
