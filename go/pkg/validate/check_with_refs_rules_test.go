//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckWithRefsRules — rule With terms must be defined and Spec-capable; duplicates report once
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckWithRefsRules(t *testing.T) {
	doc := &ast.Document{
		Path: "p.md",
		Defs: []ast.Definition{
			{Name: "domains", Kind: ast.StringListDef, Strings: []string{"a"}},
			{Name: "shape", Kind: ast.StructDef},
			{Name: "plain", Kind: ast.ConstDef, Value: "1"},
		},
		Rules: []ast.InlineRule{
			{Name: "ok", Line: 2, With: []string{"domains"}, Using: &ast.Ref{Alias: "check", Name: "F"}},
			{Name: "missing", Line: 3, With: []string{"ghost", "ghost"}, Using: &ast.Ref{Alias: "check", Name: "F"}},
			{Name: "not spec", Line: 5, With: []string{"shape", "plain"}, Using: &ast.Ref{Alias: "check", Name: "F"}},
		},
	}
	errs := checkWithRefs(doc)
	want := []string{
		`p.md:3: rule "missing" references undefined definition "ghost"`,
		`p.md:5: rule "not spec" references definition "shape" that cannot produce a Spec`,
		`p.md:5: rule "not spec" references definition "plain" that cannot produce a Spec`,
	}
	if len(errs) != len(want) {
		t.Fatalf("errs = %v, want %d errors", errs, len(want))
	}
	for i, w := range want {
		if !strings.Contains(errs[i].Error(), w) {
			t.Errorf("errs[%d] = %v, want %q", i, errs[i], w)
		}
	}
}
