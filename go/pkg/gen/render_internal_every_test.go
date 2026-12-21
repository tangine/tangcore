//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestRenderInternalEvery — tests renderInternalEvery for valid/unsupported interval, with/without until, and the per-tick do func
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRenderInternalEvery(t *testing.T) {
	t.Run("valid interval without until", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "30s", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "mailer", Name: "send"}, Node: "caseA", Once: true, Line: 3},
		}}
		if err := renderInternalEvery(&w, "news", in, 0); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		for _, want := range []string{
			"func tickNewsCaseA0(ctx tangine.Context) {\n",
			"\ttick := func(ctx tangine.Context, backing tangine.Backing) error {\n",
			"caseAVerdict, _, err := tangdownCaseVerdict(caseAGraph, ctx)",
			`tangdown.OnceDone(ctx, "once:news.tickNewsCaseA0#0")`,
			"mailer.Send(ctx, nil)",
			`interval: "30s"`,
			"\t\t_ = tick(ctx, nil) // a do error ends this tick only\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in:\n%s", want, out)
			}
		}
		if strings.Contains(out, "return\n") {
			t.Errorf("unexpected until guard when Until is empty: %q", out)
		}
	})

	t.Run("unsupported interval is an error, not a 24h fallback", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "7:00", Line: 12}
		err := renderInternalEvery(&w, "news", in, 1)
		if err == nil || !strings.Contains(err.Error(), `gen: internal line 12: unsupported interval "7:00"`) {
			t.Fatalf("err = %v, want unsupported interval error", err)
		}
		if w.Len() != 0 {
			t.Errorf("expected nothing written on error, got %q", w.String())
		}
	})

	t.Run("with until emits termination guard", func(t *testing.T) {
		var w strings.Builder
		in := ast.Internal{Kind: ast.EveryTick, Interval: "1m", Until: "doneCase"}
		if err := renderInternalEvery(&w, "news", in, 2); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "if v, _, err := tangdownCaseVerdict(doneCaseGraph, ctx); err == nil && v > 0 {\n\t\t\treturn\n") {
			t.Errorf("expected until guard: %q", out)
		}
	})
}
