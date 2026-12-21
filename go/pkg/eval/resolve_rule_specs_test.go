//ff:func feature=tangdown type=engine control=sequence
//ff:what TestResolveRuleSpecs — optional DefinitionResolver materializes with-clause rule Backing
package eval

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestResolveRuleSpecs(t *testing.T) {
	doc := &ast.Document{
		Defs:  []ast.Definition{{Name: "limit", Kind: ast.ConstDef, Value: "3", SpecRef: &ast.Ref{Name: "NewLimit"}}},
		Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Alias: "x", Name: "Backing"}, With: []string{"limit"}}},
	}
	got, err := resolveRuleSpecs(doc, definitionSpecResolver{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["r"]) != 1 || got["r"][0].SpecName() != "limit" {
		t.Fatalf("resolved=%+v", got)
	}
}
