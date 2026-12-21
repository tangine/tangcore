//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckInternalCaseRefs — tests checkInternalCaseRefs for no-internals, valid, empty-until, missing-until, missing do condition and ignored legacy run/check
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckInternalCaseRefs(t *testing.T) {
	t.Run("NoInternals", func(t *testing.T) {
		if errs := checkInternalCaseRefs(&ast.Document{}, nil); len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("Valid", func(t *testing.T) {
		doc := &ast.Document{
			Cases: []ast.Case{{Name: "a"}, {Name: "b"}},
			Internals: []ast.Internal{{Until: "a", Line: 1, Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "b", Line: 2},
				{Kind: ast.DoExec, Func: &ast.Ref{Name: "g"}, Line: 3},
			}}},
		}
		if errs := checkInternalCaseRefs(doc, nil); len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("EmptyUntil", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Until: "", Line: 1}}}
		if errs := checkInternalCaseRefs(doc, nil); len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("MissingUntil", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Until: "missing", Line: 2}}}
		errs := checkInternalCaseRefs(doc, nil)
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), "until case") {
			t.Fatalf("expected 1 until case error, got %v", errs)
		}
	})

	t.Run("MissingDoCondition", func(t *testing.T) {
		doc := &ast.Document{Path: "i.md", Internals: []ast.Internal{{Line: 3, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "ghost", Line: 4},
		}}}}
		errs := checkInternalCaseRefs(doc, nil)
		if len(errs) != 1 || errs[0].Error() != `i.md:4: internal line 3: do condition case "ghost" does not exist` {
			t.Fatalf("got %v", errs)
		}
	})

	t.Run("LegacyRunCheckNotResolved", func(t *testing.T) {
		doc := &ast.Document{Internals: []ast.Internal{{Runs: []string{"missing"}, Checks: []string{"missing"}, Line: 4}}}
		if errs := checkInternalCaseRefs(doc, nil); len(errs) != 0 {
			t.Fatalf("legacy run/check targets are rejected by checkEndpointExecs, not here; got %v", errs)
		}
	})
}
