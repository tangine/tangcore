//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestGenerateWithOptionsFuncs — a call not listed in Funcs aborts generation before any output
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestGenerateWithOptionsFuncs(t *testing.T) {
	doc := &ast.Document{
		Path:    "testdata/funcsmod/policy.md",
		Package: "p", Subject: "p",
		Sees:  []ast.See{{Alias: "c", Package: "calls"}},
		Cases: []ast.Case{{Name: "n", Nodes: []ast.Node{{Name: "x", Using: &ast.Ref{Alias: "c", Name: "Nope"}, Line: 4}}}},
	}
	out, err := GenerateWithOptions(doc, GenerateOptions{})
	if err == nil || !strings.Contains(err.Error(), "policy.md:4: rule `c`.`Nope`: \"Nope\" is not listed in Funcs") {
		t.Fatalf("err = %v, want the not-listed error", err)
	}
	if out != "" {
		t.Fatalf("out = %q, want empty on error", out)
	}
}
