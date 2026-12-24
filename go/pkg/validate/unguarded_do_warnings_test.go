//ff:func feature=tangdown type=validator control=sequence
//ff:what TestUnguardedDoWarnings — tests unguardedDoWarnings for internal-body non-do-skip, once-guarded-skip, unguarded-warning and provides/case exclusion
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestUnguardedDoWarnings(t *testing.T) {
	t.Run("OnlyInternalBodies", func(t *testing.T) {
		doc := &ast.Document{
			Cases:    []ast.Case{{Name: "x", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}}}}},
			Provides: []ast.Endpoint{{Name: "p", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}}}}},
		}
		if warnings := unguardedDoWarnings(doc); len(warnings) != 0 {
			t.Fatalf("expected no warnings outside internal bodies, got %v", warnings)
		}
	})

	t.Run("SkipsNonDoAndOnceGuarded", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Kind: ast.EveryTick, Execs: []ast.Exec{
			{Kind: ast.UndoExec, Func: &ast.Ref{Name: "f"}},
			{Kind: ast.DoExec, Once: true, Func: &ast.Ref{Name: "f"}, Node: "c"},
		}}}}
		if warnings := unguardedDoWarnings(doc); len(warnings) != 0 {
			t.Fatalf("expected no warnings, got %v", warnings)
		}
	})

	t.Run("WarnsOnUnguardedDo", func(t *testing.T) {
		doc := &ast.Document{
			Path: "doc.md",
			Internals: []ast.Internal{
				{Kind: ast.EveryTick, Line: 5, Execs: []ast.Exec{{Kind: ast.DoExec, Line: 6, Func: &ast.Ref{Alias: "m", Name: "send"}, Node: "c"}}},
				{Kind: ast.OnEvent, Line: 8, Execs: []ast.Exec{{Kind: ast.DoExec, Line: 9, Func: &ast.Ref{Name: "fn"}}}},
			},
		}
		warnings := unguardedDoWarnings(doc)
		want := []string{
			"doc.md:6: warning: internal line 5: do m.send has no once guard and runs on every tangdown:Internal trigger",
			"doc.md:9: warning: internal line 8: do fn has no once guard and runs on every tangdown:Internal trigger",
		}
		if len(warnings) != 2 || warnings[:1].Error() != want[0] || warnings[1:2].Error() != want[1] {
			t.Fatalf("warnings = %q, want %q", warnings, want)
		}
	})
}
