//ff:func feature=custom type=util control=iteration dimension=1
//ff:what fixedParams — 맵이나 고정 크기 배열 타입인 매개변수 이름([0]이 길이 때문에 panic하지 않는 것)
package custom

import "go/ast"

// fixedParams returns the names of the parameters of d whose type is a
// map or a fixed-size array: m[0] and a[0] of them do not panic on
// length (TSV-018).
func fixedParams(d *ast.FuncDecl) map[string]bool {
	names := map[string]bool{}
	for _, p := range d.Type.Params.List {
		if !fixedType(p.Type) {
			continue
		}
		for _, n := range p.Names {
			names[n.Name] = true
		}
	}
	return names
}
