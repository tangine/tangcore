//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDefinitionForm — constant, struct, string-list and file definitions parse; each malformed form is a coded error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseDefinitionForm covers every branch of parseDefinitionForm.
func TestParseDefinitionForm(t *testing.T) {
	code := func(err error) string {
		var le *lineError
		if errors.As(err, &le) {
			return le.Code
		}
		return ""
	}
	kid := []item{{Text: "has `age` as Int", Line: 2}}
	badKid := []item{{Text: "has `age` Int", Line: 2}}
	cases := []struct {
		text     string
		children []item
		kind     ast.DefKind
		code     string
	}{
		{"`x` means 650", nil, ast.ConstDef, ""},
		{"`x` means", kid, ast.StructDef, ""},
		{"`x` means [\"a\"]", nil, ast.StringListDef, ""},
		{"`x` reads `JSON` from \"./x.json\"", nil, ast.FileSpecDef, ""},
		{"x means 1", nil, 0, diag.CodeSyntax},
		{"`x` reads `JSON` from \"./x.json\"", kid, 0, diag.CodeNoNestedItems},
		{"`x` reads `JSON` from \"\"", nil, 0, diag.CodeDefinitionValue},
		{"`x` is 1", nil, 0, diag.CodeSyntax},
		{"`x` means", nil, 0, diag.CodeNestedItemsNeeded},
		{"`x` means", badKid, 0, diag.CodeSyntax},
		{"`x` means [\"a\"]", kid, 0, diag.CodeNoNestedItems},
		{"`x` means [\"a\"", nil, 0, "any"},
		{"`x` means \"open", nil, 0, "any"},
		{"`x` means 1", kid, 0, diag.CodeNoNestedItems},
	}
	for _, c := range cases {
		def, err := parseDefinitionForm(item{Text: c.text, Line: 1, Children: c.children}, "t.md")
		switch {
		case c.code == "" && (err != nil || def.Kind != c.kind || def.Name != "x"):
			t.Errorf("%q: %+v, %v; want kind %v", c.text, def, err, c.kind)
		case c.code == "any" && err == nil:
			t.Errorf("%q: err = nil, want an error", c.text)
		case c.code != "" && c.code != "any" && code(err) != c.code:
			t.Errorf("%q: err = %v, want %s", c.text, err, c.code)
		}
	}
}
