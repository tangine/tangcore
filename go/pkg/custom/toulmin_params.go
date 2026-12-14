//ff:func feature=custom type=util control=iteration dimension=1
//ff:what toulminParams — 함수 매개변수 중 toulmin.Context·toulmin.Backing 타입인 것의 이름
package custom

import "go/ast"

// toulminParams returns the names of the parameters of d typed
// toulmin.Context or toulmin.Backing (q names the toulmin package), whose
// Get gives TSV-016 its values.
func toulminParams(d *ast.FuncDecl, q qualifiers) map[string]bool {
	names := map[string]bool{}
	for _, p := range d.Type.Params.List {
		if k := typeKey(p.Type, q); k != "toulmin.Context" && k != "toulmin.Backing" {
			continue
		}
		for _, n := range p.Names {
			names[n.Name] = true
		}
	}
	return names
}
