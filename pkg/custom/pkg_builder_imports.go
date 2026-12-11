//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.imports — 파일의 import를 경로·별칭·위치로 기록한다(검사하지 않음)
package custom

import "strconv"

// imports records every import of f in source order: the path without
// quotes, the alias as written ("" when none) and the position of the
// path. Nothing is checked here.
func (b *pkgBuilder) imports(f goFile) {
	for _, s := range f.ast.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		imp := Import{Path: p, Pos: f.pos(s.Path.Pos())}
		if s.Name != nil {
			imp.Name = s.Name.Name
		}
		b.pkg.Imports = append(b.pkg.Imports, imp)
	}
}
