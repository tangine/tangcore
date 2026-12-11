//ff:func feature=custom type=parser control=selection
//ff:what pkgBuilder.spec — spec 하나: 타입은 이름을 올리고 구조체면 기록, var·const는 valueSpec(import spec은 건너뜀)
package custom

import "go/ast"

// spec handles one spec of a general declaration. A type spec declares
// its name and, for a struct type, records the struct; a var or const
// spec goes to valueSpec. Import specs are file scoped and recorded by
// imports.
func (b *pkgBuilder) spec(f goFile, s ast.Spec) {
	switch s := s.(type) {
	case *ast.TypeSpec:
		b.declare(f, s.Name)
		b.structType(f, s)
	case *ast.ValueSpec:
		b.valueSpec(f, s)
	}
}
