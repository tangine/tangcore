//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.entry — 바른 항목은 종류·in/out 이름·UsageKnown과 함께, rule·do 아닌 Fn은 TSV-008, 무효 Usage는 TSV-009로 기록한다
package custom

import (
	"go/ast"
	"reflect"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPkgBuilderEntry(t *testing.T) {
	b, _ := builderOf(t, "func Do(c tm.Context, s tm.Backing) error { c.Set(\"k\", 1); return nil }\n")
	at := diagnostic.Pos{File: "p/a.go", Line: 9, Col: 2}
	b.entry("Do", at, rawEntry{fn: ast.NewIdent("Do"), usage: "in:\n  a: string\n  b: int64\nout:\n  c: string\n"})
	b.entry("Bad", at, rawEntry{usage: "in: ["})
	want := []Func{
		{Name: "Do", Kind: KindDo, In: []string{"a", "b"}, Out: []string{"c"}, UsageKnown: true, Pos: at},
		{Name: "Bad", Pos: at},
	}
	if !reflect.DeepEqual(b.pkg.Funcs, want) {
		t.Errorf("funcs = %+v", b.pkg.Funcs)
	}
	if got := diagCodes("", b.diags); !slices.Equal(got, []string{"p/a.go:9:2 " + CodeFuncsEntry, "p/a.go:9:2 " + CodeFuncsUsage}) {
		t.Errorf("diags = %v", got)
	}
}
