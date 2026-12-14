//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.contextAsserts — Context·Backing의 Get 값을 한 값으로 단언하면 TSV-016, comma-ok·type switch·다른 값·toulmin 아닌 매개변수는 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderContextAsserts(t *testing.T) {
	src := "package p\n\n" +
		"import tm \"github.com/toulminhq/toulmin/go/pkg/toulmin\"\n\n" +
		"func a(c tm.Context, s tm.Backing) string { v, _ := c.Get(\"k\"); return v.(string) }\n" + // 5
		"func b(c tm.Context) string { var v, _ = c.Get(\"k\"); x := v.(*T); return x.n }\n" + // 6
		"func g(s tm.Backing) any { v, _ := s.Get(\"k\"); return v.(int) }\n" + // 7
		"func d(c tm.Context) string { v, _ := c.Get(\"k\"); x, _ := v.(string); return x }\n" + // 8
		"func e(c tm.Context) string { v, _ := c.Get(\"k\"); var x, ok = v.(string); _ = ok; return x }\n" + // 9
		"func f(c tm.Context) { v, _ := c.Get(\"k\"); switch v.(type) {} }\n" + // 10
		"func h(c other.Context, w any) string { v, _ := c.Get(\"k\"); return v.(string) + w.(string) }\n" + // 11
		"func i(c tm.Context, w any) string { _, _ = c.Get(\"k\"); return w.(string) }\n" // 12
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) {
		b.contextAsserts(f, d, fileQualifiers(f.ast))
	})
	want := []string{"p/a.go:5:72 " + CodeContextAssert, "p/a.go:6:59 " + CodeContextAssert, "p/a.go:7:55 " + CodeContextAssert}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
