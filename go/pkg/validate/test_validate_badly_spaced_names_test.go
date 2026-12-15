//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestValidateBadlySpacedNames — Validate rejects whitespace-malformed names in an AST that bypassed the parser
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestValidateBadlySpacedNames pins the B5 defence line: the parsers reject
// names with leading/trailing or consecutive whitespace, but an AST that
// arrives another way (a hand-built Document, a foreign loader) must still
// fail Validate with each offending name located at its line.
func TestValidateBadlySpacedNames(t *testing.T) {
	doc := &ast.Document{
		Path:    "id.md",
		Package: "p", Subject: "t",
		Rules: []ast.InlineRule{
			{Name: " a ", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 5},
			{Name: "a  b", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 6},
		},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "r", Role: ast.GeneralRule, Line: 9}}, Line: 8}},
	}
	err := Validate(doc)
	if err == nil {
		t.Fatal("Validate accepted badly spaced names")
	}
	for _, want := range []string{
		`id.md:5: Rules entry " a " has leading or trailing whitespace`,
		`id.md:6: Rules entry "a  b" contains consecutive whitespace`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Validate error missing %q; got:\n%v", want, err)
		}
	}
}
