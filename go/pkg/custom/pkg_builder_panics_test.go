//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.panics — 본문(함수 리터럴 안 포함)의 panic은 TSV-015, panic 하나뿐인 rule·do 껍데기(TSV-014)와 panic 없는 함수는 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderPanics(t *testing.T) {
	src := "package p\n\n" +
		"import tm \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n" +
		"func a(n int) int { if n < 0 { panic(\"neg\") }; return n }\n" + // 5
		"func b() { f := func() { panic(1) }; f() }\n" + // 6
		"func Do(c tm.Context, s tm.Backing) error { panic(\"TODO\") }\n" + // 7: stub, TSV-014
		"func helper() { panic(\"TODO\") }\n" + // 8: not a host function
		"func ok(n int) error { return nil }\n" // 9
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) { b.panics(f, d, fileQualifiers(f.ast)) })
	want := []string{"p/a.go:5:32 " + CodePanic, "p/a.go:6:26 " + CodePanic, "p/a.go:8:17 " + CodePanic}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
