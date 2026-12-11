//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.firstIndexes — 가드 없는 x[0]·s.items[0]은 TSV-018, len·range·"" 비교·맵·고정 배열 매개변수·0 아닌 첨자는 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderFirstIndexes(t *testing.T) {
	src := "package p\n\n" +
		"func a(xs []int) int { return xs[0] }\n" + // 3
		"func b(s S) int { return s.items[0] }\n" + // 4
		"func c(xs []int) int { if len(xs) == 0 { return 0 }; return xs[0] }\n" +
		"func d(xs []int) int { for range xs { return xs[0] }; return 0 }\n" +
		"func e(s string) byte { if s == \"\" { return 0 }; return s[0] }\n" +
		"func f(m map[int]string, a [2]int) string { _ = a[0]; return m[0] }\n" +
		"func g(xs []int) int { return xs[1] }\n" +
		"func h(s S) int { if len(s.items) > 0 { return s.items[0] }; return 0 }\n" +
		"func i() byte { return f()[0] }\n"
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) { b.firstIndexes(f, d) })
	want := []string{"p/a.go:3:31 " + CodeFirstIndex, "p/a.go:4:26 " + CodeFirstIndex}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
