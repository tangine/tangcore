//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckNameForms — malformed names arriving straight in an AST (NUL, bad UTF-8, tab, empty) are rejected
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestCheckNameForms feeds an AST no parser would produce (as a .geul stream
// or a program could) and checks Validate's defensive name-form pass.
func TestCheckNameForms(t *testing.T) {
	doc := &ast.Document{
		Path:    "x.geul",
		Package: "p", Subject: "t",
		Sees: []ast.See{{Alias: "m", Package: "x/m", Line: 1}},
		Cases: []ast.Case{{
			Name: "c\x00", Line: 2,
			Nodes: []ast.Node{
				{Name: "a\xff", Line: 3, Using: &ast.Ref{Alias: "m", Name: "is\tA"}},
				{Name: "ok", Line: 4, With: []string{""}},
			},
		}},
	}
	got := newMultiError(checkNameForms(doc)).Error()
	want := "x.geul:2: case name \"c\\x00\" contains a control character\n" +
		"x.geul:3: node name \"a\\xff\" is not valid UTF-8\n" +
		"x.geul:3: function reference \"is\\tA\" contains a control character\n" +
		"x.geul:4: with term \"\" is empty"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if errs := checkNameForms(&ast.Document{Package: "p", Subject: "fine name"}); len(errs) != 0 {
		t.Fatalf("clean doc: %v", errs)
	}
}
