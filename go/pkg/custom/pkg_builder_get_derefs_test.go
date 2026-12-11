//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.getDerefs — Get*·Find* 메서드 결과의 필드 읽기는 TSV-020, 받아서 검사·메서드 호출 사슬·import한 패키지 함수·Getenv 같은 이름은 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderGetDerefs(t *testing.T) {
	src := "package p\n\n" +
		"import \"example.com/store\"\n\n" +
		"func a(r R) string { return r.GetUser(\"id\").Name }\n" + // 5
		"func b(r R) string { return r.repo.FindByID(1).Name }\n" + // 6
		"func c(r R) string { return r.Get().Name }\n" + // 7
		"func d(r R) string { u := r.GetUser(\"id\"); if u == nil { return \"\" }; return u.Name }\n" +
		"func e(r R) string { return r.GetUser(\"id\").GetName() }\n" +
		"func f() string { return store.GetUser(\"id\").Name }\n" +
		"func g(r R) string { return r.Getenv().Name + r.Fetch().Name }\n"
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) { b.getDerefs(f, d.Body) })
	want := []string{"p/a.go:5:29 " + CodeGetDeref, "p/a.go:6:29 " + CodeGetDeref, "p/a.go:7:29 " + CodeGetDeref}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
