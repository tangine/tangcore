//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.spec — 타입 spec은 이름과 구조체, 값 spec은 이름마다, import spec은 아무것도 올리지 않는다
package custom

import (
	"go/ast"
	"testing"
)

func TestPkgBuilderSpec(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nimport \"fmt\"\n\ntype S struct{}\n\nvar a, b = 1, fmt.Sprint\n")
	b := newBuilder()
	for _, d := range f.ast.Decls {
		b.spec(f, d.(*ast.GenDecl).Specs[0])
	}
	if len(b.names) != 3 || len(b.pkg.Structs) != 1 || b.pkg.Structs[0].Name != "S" {
		t.Errorf("names %v structs %+v", b.names, b.pkg.Structs)
	}
}
