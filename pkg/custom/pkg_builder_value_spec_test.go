//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.valueSpec — 이름마다 올리고, 처음 보는 Funcs만 자기 초기값과 함께 둔다(값 수가 이름 수와 다르거나 없으면 초기값 nil)
package custom

import (
	"go/ast"
	"testing"
)

func TestPkgBuilderValueSpec(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nvar a, Funcs = 1, 2\n\nvar Funcs = 3\n\nvar x, Funcs = f()\n")
	spec := func(i int) *ast.ValueSpec { return f.ast.Decls[i].(*ast.GenDecl).Specs[0].(*ast.ValueSpec) }
	b := newBuilder()
	b.valueSpec(f, spec(0))
	b.valueSpec(f, spec(1))
	if b.funcs == nil || b.funcs.name != spec(0).Names[1] || b.funcs.value != spec(0).Values[1] || len(b.names) != 2 || len(b.diags) != 1 {
		t.Errorf("funcs %+v names %v diags %v", b.funcs, b.names, b.diags)
	}
	c := newBuilder()
	c.valueSpec(f, spec(2))
	if c.funcs == nil || c.funcs.value != nil {
		t.Errorf("funcs %+v", c.funcs)
	}
}
