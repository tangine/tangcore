//ff:func feature=custom type=util control=iteration dimension=1
//ff:what ptrMaps — 함수 매개변수·본문 선언·파일 맨 위 var 중 값이 포인터인 맵(map[K]*V)의 이름
package custom

import "go/ast"

// ptrMaps returns the names of the maps with pointer values (map[K]*V)
// in reach of d: its parameters, the variables its body declares or
// assigns such a map, and the package-level variables of the same file
// (TSV-019). Names are matched without scopes.
func ptrMaps(f goFile, d *ast.FuncDecl) map[string]bool {
	names := map[string]bool{}
	for _, p := range d.Type.Params.List {
		if ptrMapType(p.Type) {
			addNames(names, p.Names)
		}
	}
	addPtrMaps(names, d.Body)
	for _, decl := range f.ast.Decls {
		if g, ok := decl.(*ast.GenDecl); ok {
			addPtrMaps(names, g)
		}
	}
	return names
}
