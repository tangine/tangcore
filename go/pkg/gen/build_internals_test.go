//ff:func feature=tango type=codegen control=sequence
//ff:what TestBuildInternals — tests buildInternals for EveryTick and OnEvent branches, legacy run/check, do-specs and unsupported interval errors, plus empty list
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestBuildInternals(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var w strings.Builder
		if err := buildInternals(&w, &genContext{Doc: &ast.Document{}}); err != nil || w.String() != "" {
			t.Errorf("expected no output, got %q, %v", w.String(), err)
		}
	})

	t.Run("every and on", func(t *testing.T) {
		doc := &ast.Document{
			Internals: []ast.Internal{
				{Kind: ast.EveryTick, Interval: "30s"},
				{Kind: ast.OnEvent, Event: "start"},
			},
		}
		var w strings.Builder
		if err := buildInternals(&w, &genContext{Doc: doc}); err != nil {
			t.Fatal(err)
		}
		out := w.String()
		if !strings.Contains(out, "ticker := time.NewTicker") {
			t.Errorf("expected every-tick runner rendered, got:\n%s", out)
		}
		if !strings.Contains(out, `handles the "start" event`) {
			t.Errorf("expected on-event handler rendered, got:\n%s", out)
		}
	})

	t.Run("legacy run/check lists", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Runs: []string{"c"}, Line: 3}}}
		var w strings.Builder
		if err := buildInternals(&w, &genContext{Doc: doc}); err == nil || err.Error() != "gen: internal line 3: run/check statements are not generated (name the case in a do statement's condition)" {
			t.Errorf("err = %v, want the legacy run/check error", err)
		}
	})

	t.Run("do with a number argument beyond int64", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "99999999999999999999"}}, Line: 5},
		}}}}
		var w strings.Builder
		if err := buildInternals(&w, &genContext{Doc: doc}); err == nil || !strings.Contains(err.Error(), `gen: internal line 5: do f argument "a": number 99999999999999999999 does not fit int64`) {
			t.Errorf("err = %v, want the do-specs error", err)
		}
	})

	t.Run("unsupported interval", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "garbage"}}}
		var w strings.Builder
		if err := buildInternals(&w, &genContext{Doc: doc}); err == nil || !strings.Contains(err.Error(), "unsupported interval") {
			t.Errorf("err = %v, want unsupported interval", err)
		}
	})
}
