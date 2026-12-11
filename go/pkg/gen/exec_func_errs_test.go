//ff:func feature=tango type=validator control=sequence
//ff:what TestExecFuncErrs — skips funcless and unaliased do statements; checks aliased ones (kind, in/out names)
package gen

import (
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestExecFuncErrs(t *testing.T) {
	const p = "testdata/funcsmod/policy.md"
	doc := &ast.Document{Path: p, Sees: []ast.See{{Alias: "c", Package: "example.com/funcsmod/calls"}}}
	execs := []ast.Exec{
		{Kind: ast.DoExec, Line: 1},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "local"}, Line: 2},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 3,
			Args: []ast.DoArg{{Name: "code"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "id"}}},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 4,
			Args: []ast.DoArg{{Name: "bogus"}}, Outputs: []ast.DoOutput{{Key: "r", Name: "nope"}}},
	}
	errs := execFuncErrs(doc, map[string]*funcsTable{}, execs)
	want := []string{
		p + ":4: do `c`.`Respond`: argument \"bogus\" is not an in: name in the Usage of \"Respond\" (allowed: code, message)",
		p + ":4: do `c`.`Respond`: output \"nope\" is not an out: name in the Usage of \"Respond\" (allowed: id)",
	}
	if len(errs) != len(want) || errs[0].Error() != want[0] || errs[1].Error() != want[1] {
		t.Fatalf("got %v, want %v", errs, want)
	}
	if errs := execFuncErrs(doc, nil, nil); errs != nil {
		t.Errorf("no execs: got %v", errs)
	}
}
