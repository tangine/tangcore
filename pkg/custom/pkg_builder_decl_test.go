//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.decl — 함수 선언과 일반 선언을 각각 넘긴다
package custom

import "testing"

func TestPkgBuilderDecl(t *testing.T) {
	b := newBuilder()
	f := mustGoFile(t, "p/a.go", "package p\n\nfunc f() {}\n\nvar v = 1\n")
	for _, d := range f.ast.Decls {
		b.decl(f, d)
	}
	if _, ok := b.names["f"]; !ok || len(b.names) != 2 {
		t.Errorf("names = %v", b.names)
	}
}
