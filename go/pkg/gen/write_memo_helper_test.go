//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestWriteMemoHelper — tests writeMemoHelper emits the memo key, scope and generic tangdownMemo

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
		`const tangdownMemoKey = "tangdown:memo"`,
		"func tangdownMemoScope(ctx tangine.Context) func() {",
		"return func() { ctx.Set(tangdownMemoKey, prev) }",
		"func tangdownMemo[V float64 | bool](ctx tangine.Context, backing tangine.Backing, fn func(tangine.Context, tangine.Backing) (V, any)) (float64, any) {",
		`key := fmt.Sprintf("%p#%#v", fn, backing)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
