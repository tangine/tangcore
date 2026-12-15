//ff:func feature=tango type=codegen control=sequence
//ff:what TestBuildProvides — tests buildProvides for empty and non-empty Provides lists and the legacy run/check and do-backing errors
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestBuildProvides(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{}}
		var w strings.Builder
		if err := buildProvides(&w, gc); err != nil {
			t.Fatal(err)
		}
		if w.String() != "" {
			t.Errorf("expected no output, got %q", w.String())
		}
	})

	t.Run("non-empty", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{Package: "p", Subject: "s", Provides: []ast.Endpoint{
			{Name: "endpoint one", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "case one", Once: true}}},
		}}}
		var w strings.Builder
		if err := buildProvides(&w, gc); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "func EndpointOne(ctx toulmin.Context, backing toulmin.Backing) error {") ||
			!strings.Contains(out, `"once:s.endpoint one#0"`) {
			t.Errorf("expected endpoint rendered, got:\n%s", out)
		}
	})

	t.Run("legacy run/check lists stop before the endpoint is rendered", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{Provides: []ast.Endpoint{
			{Name: "first"},
			{Name: "second", Checks: []string{"case one"}, Line: 12},
		}}}
		var w strings.Builder
		err := buildProvides(&w, gc)
		if err == nil || err.Error() != `gen: provides "second" line 12: run/check statements are not generated (name the case in a do statement's condition)` {
			t.Fatalf("err = %v, want the legacy run/check error", err)
		}
		if out := w.String(); !strings.Contains(out, "func First") || strings.Contains(out, "func Second") {
			t.Errorf("want only the first endpoint rendered, got:\n%s", out)
		}
	})

	t.Run("do with a number argument beyond int64 is refused", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{Provides: []ast.Endpoint{{Name: "pay", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "99999999999999999999"}}, Line: 4},
		}}}}}
		var w strings.Builder
		err := buildProvides(&w, gc)
		if err == nil || !strings.Contains(err.Error(), `gen: provides "pay" line 4: do f argument "a": number 99999999999999999999 does not fit int64`) {
			t.Fatalf("err = %v, want the do-backing error", err)
		}
	})
}
