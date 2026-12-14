//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.finish — Funcs 없는 패키지의 공개 rule·do는 TSV-010, Funcs를 읽을 수 없으면 TSV-007만(TSV-010 없음)
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderFinish(t *testing.T) {
	const do = "func Do(c tm.Context, s tm.Backing) error { c.Set(\"k\", 1); return nil }\n"
	b, _ := builderOf(t, do)
	b.finish()
	if got := diagCodes("", b.diags); !slices.Equal(got, []string{"p/a.go:5:6 " + CodeUnregistered}) {
		t.Errorf("no Funcs: %v", got)
	}
	c, _ := builderOf(t, do+"var Funcs = tm.Registry(nil)\n")
	c.finish()
	if got := diagCodes("", c.diags); !slices.Equal(got, []string{"p/a.go:6:5 " + CodeFuncsLiteral}) {
		t.Errorf("unreadable Funcs: %v", got)
	}
}
