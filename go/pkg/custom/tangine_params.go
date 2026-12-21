//ff:func feature=custom type=util control=iteration dimension=1
//ff:what tangineParams — 함수 매개변수 중 tangine.Context·tangine.Backing 타입인 것의 이름
package custom

import "go/ast"

// tangineParams returns the names of the parameters of d typed
// tangine.Context or tangine.Backing (q names the tangine package), whose
// Get gives TSV-016 its values.
func tangineParams(d *ast.FuncDecl, q qualifiers) map[string]bool {
	names := map[string]bool{}
	for _, p := range d.Type.Params.List {
		if k := typeKey(p.Type, q); k != "tangine.Context" && k != "tangine.Backing" {
			continue
		}
		for _, n := range p.Names {
			names[n.Name] = true
		}
	}
	return names
}
