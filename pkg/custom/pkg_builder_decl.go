//ff:func feature=custom type=parser control=selection
//ff:what pkgBuilder.decl — 최상위 선언 하나를 가른다: 함수 선언은 funcDecl, 일반 선언(type·var·const)은 genDecl
package custom

import "go/ast"

// decl sorts one top-level declaration of f. A file that parsed has no
// BadDecl, so only function and general declarations come here.
func (b *pkgBuilder) decl(f goFile, d ast.Decl) {
	switch d := d.(type) {
	case *ast.FuncDecl:
		b.funcDecl(f, d)
	case *ast.GenDecl:
		b.genDecl(f, d)
	}
}
