//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.funcDecl — 메서드는 건너뛰고, 패키지 함수는 이름을 올리고 처음 선언만 종류·까닭·위치와 함께 기록한다. 본문이 껍데기인 rule·do 함수는 TSV-014
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderFuncDecl(t *testing.T) {
	src := "package p\n\nimport \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n" +
		"type T struct{}\n" + // 5
		"func (T) M() {}\n" + // 6
		"func helper() {}\n" + // 7
		"func Do(ctx toulmin.Context, s toulmin.Backing) error { return nil }\n" + // 8
		"func Do() {}\n" // 9
	f := mustGoFile(t, "p/a.go", src)
	b := newBuilder()
	for _, d := range f.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			b.funcDecl(f, fd)
		}
	}
	want := topFunc{name: "Do", kind: KindDo, pos: f.pos(f.ast.Decls[4].(*ast.FuncDecl).Name.Pos())}
	if len(b.fnList) != 2 || b.fnList[0].name != "helper" || b.fnList[0].reason == "" || b.fnList[1] != want || b.fns["Do"] != want {
		t.Errorf("fns = %+v", b.fnList)
	}
	if _, ok := b.names["M"]; ok || len(b.names) != 2 {
		t.Errorf("names = %v", b.names)
	}
	if got := diagCodes("", b.diags); !slices.Equal(got, []string{"p/a.go:8:6 " + CodeStub, "p/a.go:9:6 " + CodeDuplicate}) {
		t.Errorf("diags = %v", got)
	}
}
