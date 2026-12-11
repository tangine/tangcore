//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.genDecl — 일반 선언(type·var·const, import 빼고)의 spec마다 spec을 부른다
package custom

import "go/ast"

// genDecl passes every spec of a type, var or const declaration to spec.
// Import declarations are recorded by imports and their names are file
// scoped, so they are skipped.
func (b *pkgBuilder) genDecl(f goFile, d *ast.GenDecl) {
	for _, s := range d.Specs {
		b.spec(f, s)
	}
}
