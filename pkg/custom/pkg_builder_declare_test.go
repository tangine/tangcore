//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.declare — 처음 이름은 위치를 남기고, 두 번째는 첫 위치를 담아 TSV-006, init과 _는 몇 번이든 허용
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderDeclare(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n")
	b := newBuilder()
	for _, n := range []string{"x", "init", "init", "_", "_", "x"} {
		b.declare(f, ast.NewIdent(n))
	}
	if got := diagCodes("", b.diags); !slices.Equal(got, []string{"p/a.go:0:0 " + CodeDuplicate}) || len(b.names) != 1 {
		t.Errorf("diags %v names %v", got, b.names)
	}
	if b.diags[0].Message != "x is declared again in internal/p; first declared at p/a.go:0:0" {
		t.Errorf("message = %q", b.diags[0].Message)
	}
}
