//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.structType — 구조체 타입만 이름·위치·필드로 기록하고, 다른 타입(별칭, 정의 타입)은 건너뛴다
package custom

import (
	"go/ast"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPkgBuilderStructType(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\ntype In struct {\n\tA, B int\n\tC string `json:\"c\"`\n}\n\ntype N int\n\ntype Al = In\n")
	b := newBuilder()
	for _, d := range f.ast.Decls {
		b.structType(f, d.(*ast.GenDecl).Specs[0].(*ast.TypeSpec))
	}
	if len(b.pkg.Structs) != 1 {
		t.Fatalf("structs = %+v", b.pkg.Structs)
	}
	s := b.pkg.Structs[0]
	if s.Name != "In" || s.Pos != (diagnostic.Pos{File: "p/a.go", Line: 3, Col: 6}) || len(s.Fields) != 3 || s.Fields[2].Tag != `json:"c"` {
		t.Errorf("struct = %+v", s)
	}
}
