//ff:func feature=tango type=codegen control=sequence
//ff:what TestWriteCtxArgHelper — tests writeCtxArgHelper emits tangoCtxArg reading through toulmin Backing.Get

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
	if !strings.Contains(got, "func tangoCtxArg(ctx toulmin.Context, path ...string) any {") ||
		!strings.Contains(got, `toulmin.Backing{toulmin.InSpec{Path: path}}.Get(ctx, "")`) {
		t.Errorf("unexpected helper: %q", got)
	}
}
