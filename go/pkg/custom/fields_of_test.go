//ff:func feature=custom type=test control=sequence
//ff:what fieldsOf — 이름 여럿은 필드 여럿, 임베드는 이름 없이 타입 위치로, 타입은 원문, 태그는 따옴표를 벗긴다(raw·해석 문자열 모두)
package custom

import (
	"go/ast"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFieldsOf(t *testing.T) {
	src := "package p\n\ntype S struct {\n\tA, B []*time.Time `json:\"a\"`\n\t*Base\n\tC map[string]any \"db:\\\"c\\\"\"\n}\n"
	f := mustGoFile(t, "p/a.go", src)
	list := f.ast.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.StructType).Fields.List
	ab := fieldsOf(f, list[0])
	emb := fieldsOf(f, list[1])
	c := fieldsOf(f, list[2])
	if len(ab) != 2 || ab[0] != (Field{Name: "A", Type: "[]*time.Time", Tag: `json:"a"`, Pos: diagnostic.Pos{File: "p/a.go", Line: 4, Col: 2}}) || ab[1].Name != "B" || ab[1].Pos.Col != 5 {
		t.Errorf("A, B = %+v", ab)
	}
	if len(emb) != 1 || emb[0] != (Field{Type: "*Base", Pos: diagnostic.Pos{File: "p/a.go", Line: 5, Col: 2}}) {
		t.Errorf("embedded = %+v", emb)
	}
	if len(c) != 1 || c[0].Type != "map[string]any" || c[0].Tag != `db:"c"` {
		t.Errorf("C = %+v", c)
	}
}
