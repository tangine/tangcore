//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.unregistered — Funcs에 없는 공개 rule·do만 TSV-010(종류 없는 함수·비공개 함수·등록된 함수는 건너뜀)
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderUnregistered(t *testing.T) {
	b, _ := builderOf(t, "func Helper() {}\n"+ // 5
		"func do(c tm.Context, s tm.Backing) error { c.Set(\"k\", 1); return nil }\n"+ // 6
		"func Done(c tm.Context, s tm.Backing) error { c.Set(\"k\", 1); return nil }\n"+ // 7
		"func Rule(c tm.Context, s tm.Backing) (float64, any) { return -1, nil }\n") // 8
	b.pkg.Funcs = []Func{{Name: "Done"}}
	b.unregistered()
	if got := diagCodes("", b.diags); !slices.Equal(got, []string{"p/a.go:8:6 " + CodeUnregistered}) || b.diags[0].Message[:28] != "exported rule function Rule " {
		t.Errorf("diags = %v %v", got, b.diags)
	}
}
