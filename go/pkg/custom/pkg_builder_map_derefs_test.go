//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.mapDerefs — 포인터 값 맵(매개변수·make·리터럴·var·파일 맨 위 var)의 m[k].F는 TSV-019, comma-ok·값 맵·슬라이스·메서드 호출은 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderMapDerefs(t *testing.T) {
	src := "package p\n\n" +
		"var plans = map[string]*P{}\n" + // 3
		"func a(m map[string]*P, k string) int { return m[k].n }\n" + // 4
		"func b(k string) int { m := make(map[string]*P); return m[k].n }\n" + // 5
		"func c(k string) int { var m map[string]*P; return m[k].n }\n" + // 6
		"func d(k string) int { return plans[k].n }\n" + // 7
		"func e(m map[string]*P, k string) int { v, ok := m[k]; if !ok || v == nil { return 0 }; return v.n }\n" +
		"func f(m map[string]P, k string) int { return m[k].n }\n" +
		"func g(xs []*P, i int) int { return xs[i].n }\n" +
		"func h(m map[string]*P, k string) int { return m[k].N() }\n"
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) { b.mapDerefs(f, d) })
	want := []string{
		"p/a.go:4:48 " + CodeMapDeref,
		"p/a.go:5:57 " + CodeMapDeref,
		"p/a.go:6:52 " + CodeMapDeref,
		"p/a.go:7:31 " + CodeMapDeref,
	}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
