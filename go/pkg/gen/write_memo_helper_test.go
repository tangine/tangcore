//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestWriteMemoHelper — tests writeMemoHelper emits the memo key, scope and generic tangoMemo

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestWriteMemoHelper(t *testing.T) {
	var w strings.Builder
	writeMemoHelper(&w)
	got := w.String()
	for _, want := range []string{
		`const tangoMemoKey = "tango:memo"`,
		"func tangoMemoScope(ctx toulmin.Context) func() {",
		"return func() { ctx.Set(tangoMemoKey, prev) }",
		"func tangoMemo[V float64 | bool](ctx toulmin.Context, backing toulmin.Backing, fn func(toulmin.Context, toulmin.Backing) (V, any)) (float64, any) {",
		`key := fmt.Sprintf("%p#%#v", fn, backing)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
