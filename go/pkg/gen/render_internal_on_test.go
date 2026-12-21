//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestRenderInternalOn — tests renderInternalOn writes a do func for an empty and a non-empty body
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRenderInternalOn(t *testing.T) {
	t.Run("empty body", func(t *testing.T) {
		var w strings.Builder
		renderInternalOn(&w, "s", ast.Internal{Kind: ast.OnEvent, Event: "sensor.press"}, 0)
		want := "// onSSensorpress0 handles the \"sensor.press\" event. TODO: wire this to the event source.\n" +
			"func onSSensorpress0(ctx tangine.Context, backing tangine.Backing) error {\n\treturn nil\n}\n\n"
		if got := w.String(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("do statements with once keys owned by the handler name", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.OnEvent, Event: "start", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "boot"}, Line: 2},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "warm"}, Node: "ready", Once: true, Line: 3},
		}}
		renderInternalOn(&w, "s", in, 1)
		out := w.String()
		for _, want := range []string{
			"func onSStart1(ctx tangine.Context, backing tangine.Backing) error {\n",
			"\tif err := boot(ctx, nil); err != nil {\n",
			"\treadyVerdict, _, err := tangdownCaseVerdict(readyGraph, ctx)\n",
			`tangdown.OnceDone(ctx, "once:s.onSStart1#1")`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in:\n%s", want, out)
			}
		}
	})
}
