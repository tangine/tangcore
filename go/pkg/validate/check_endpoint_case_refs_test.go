//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckEndpointCaseRefs — tests checkEndpointCaseRefs for no endpoints, missing/unconditional do conditions and ignored legacy run/check via subtests
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckEndpointCaseRefs(t *testing.T) {
	t.Run("NoEndpoints", func(t *testing.T) {
		if errs := checkEndpointCaseRefs(&ast.Document{}, nil); len(errs) != 0 {
			t.Fatalf("expected no errors, got %v", errs)
		}
	})

	t.Run("DoConditionCase", func(t *testing.T) {
		doc := &ast.Document{
			Path:  "e.md",
			Cases: []ast.Case{{Name: "x"}},
			Provides: []ast.Endpoint{
				{Name: "ep", Line: 4, Execs: []ast.Exec{
					{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "x", Line: 5},
					{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "ghost", Unless: true, Line: 6},
					{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Line: 7},
				}},
			},
		}
		errs := checkEndpointCaseRefs(doc, nil)
		if len(errs) != 1 || errs[0].Error() != `e.md:6: provides "ep": do condition case "ghost" does not exist` {
			t.Fatalf("expected one do condition error at line 6, got %v", errs)
		}
	})

	t.Run("LegacyRunCheckNotResolved", func(t *testing.T) {
		doc := &ast.Document{Provides: []ast.Endpoint{{Name: "ep", Runs: []string{"missing"}, Checks: []string{"missing"}, Line: 2}}}
		if errs := checkEndpointCaseRefs(doc, nil); len(errs) != 0 {
			t.Fatalf("legacy run/check targets are rejected by checkEndpointExecs, not here; got %v", errs)
		}
	})
}
