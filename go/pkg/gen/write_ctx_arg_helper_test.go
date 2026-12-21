//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestWriteCtxArgHelper — tests writeCtxArgHelper emits tangdownCtxArg reading through tangine Backing.Get

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestWriteCtxArgHelper(t *testing.T) {
	var w strings.Builder
	writeCtxArgHelper(&w)
	got := w.String()
	if !strings.Contains(got, "func tangdownCtxArg(ctx tangine.Context, path ...string) any {") ||
		!strings.Contains(got, `tangine.Backing{tangine.InSpec{Path: path}}.Get(ctx, "")`) {
		t.Errorf("unexpected helper: %q", got)
	}
}
