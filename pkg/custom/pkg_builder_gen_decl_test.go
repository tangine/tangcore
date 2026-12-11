//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.genDecl — 묶은 선언의 spec을 모두 넘긴다(import 선언은 이름을 올리지 않음)
package custom

import (
	"go/ast"
	"testing"
)

func TestPkgBuilderGenDecl(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nimport \"fmt\"\n\nconst (\n\tA = 1\n\tB = 2\n)\n\nvar _ = fmt.Sprint\n")
	b := newBuilder()
	b.genDecl(f, f.ast.Decls[0].(*ast.GenDecl))
	b.genDecl(f, f.ast.Decls[1].(*ast.GenDecl))
	if len(b.names) != 2 {
		t.Errorf("names = %v", b.names)
	}
}
