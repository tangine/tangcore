//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckAliasKinds — nothing for a single document; checking then function-call violations in the package check
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestCheckAliasKinds(t *testing.T) {
	doc := &ast.Document{Path: "a.md",
		Sees:  []ast.See{{Alias: "log", Package: "log"}, {Alias: "adm", Package: "admin"}},
		Defs:  []ast.Definition{{Name: "k", SpecRef: &ast.Ref{Alias: "adm", Name: "K"}, Line: 3}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "n", Checking: &ast.Ref{Alias: "log", Name: "x"}, Line: 6}}}},
	}
	if errs := checkAliasKinds(doc, nil); errs != nil {
		t.Fatalf("single document: %v", errs)
	}
	errs := checkAliasKinds(doc, map[string]map[string]bool{"adm": nil})
	if len(errs) != 2 {
		t.Fatalf("got %v", errs)
	}
	first, second := errs[0].(diag.Diagnostic), errs[1].(diag.Diagnostic)
	if first.Code != diag.CodeRefKind || first.Pos.Line != 6 || second.Code != diag.CodeRefKind || second.Pos.Line != 3 {
		t.Fatalf("got %v", errs)
	}
	if got := errs[0].Error(); got != `a.md:6: case "c": node "n" checks case "x" through "log", which names a Go package, not a TANGDOWN package` {
		t.Fatalf("message: %s", got)
	}
	if got := errs[1].Error(); got != `a.md:3: definition "k" calls a function through "adm", which names a TANGDOWN package, not a Go package` {
		t.Fatalf("message: %s", got)
	}
}
