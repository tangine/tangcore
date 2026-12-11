//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what pkgBuilder.structType — 타입 선언이 구조체면 이름·위치·필드(이름·타입 원문·태그·위치)를 기록한다
package custom

import "go/ast"

// structType records the type spec s when it declares a struct type
// (type X struct{...}; an alias or another type is not a struct). Each
// field gives one Field per name, or one with an empty name when
// embedded.
func (b *pkgBuilder) structType(f goFile, s *ast.TypeSpec) {
	st, ok := s.Type.(*ast.StructType)
	if !ok {
		return
	}
	out := Struct{Name: s.Name.Name, Pos: f.pos(s.Name.Pos())}
	for _, fld := range st.Fields.List {
		out.Fields = append(out.Fields, fieldsOf(f, fld)...)
	}
	b.pkg.Structs = append(b.pkg.Structs, out)
}
