//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestInlineRuleFuncErrs — skips rules without a host function and unaliased rules; checks aliased using entries (listed, kind, `{…}` names)
package gen

import (
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestInlineRuleFuncErrs(t *testing.T) {
	const p = "testdata/funcsmod/policy.md"
	doc := &ast.Document{Path: p, Sees: []ast.See{{Alias: "c", Package: "example.com/funcsmod/calls"}}, Rules: []ast.InlineRule{
		{Name: "none", Line: 1},
		{Name: "local", Using: &ast.Ref{Name: "Nope"}, Line: 2},
		{Name: "ok", Using: &ast.Ref{Alias: "c", Name: "Allow"}, Line: 3},
		{Name: "do", Using: &ast.Ref{Alias: "c", Name: "Respond"}, Line: 4},
		{Name: "args", Using: &ast.Ref{Alias: "c", Name: "Allow"}, Args: []ast.DoArg{{Name: "user-id"}, {Name: "bogus"}}, Line: 5},
	}}
	errs := inlineRuleFuncErrs(doc, map[string]*funcsTable{})
	want := []string{
		p + ":4: rule `c`.`Respond`: \"Respond\" in Funcs of package \"example.com/funcsmod/calls\" is a do function; a tango:Rules entry needs a rule function",
		p + ":5: rule `c`.`Allow`: argument \"bogus\" is not an in: name in the Usage of \"Allow\" (allowed: user-id)",
	}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want %v", errs, want)
	}
	for i := range want {
		if errs[i].Error() != want[i] {
			t.Errorf("error %d:\n got  %s\n want %s", i, errs[i], want[i])
		}
	}
}
