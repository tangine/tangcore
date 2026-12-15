//ff:func feature=tango type=engine control=sequence
//ff:what TestCompileDocument — materialization and rule-Spec errors abort; derived Backing reach the compiled rule
package eval

import (
	"errors"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestCompileDocument(t *testing.T) {
	fileDoc := &ast.Document{Path: "/p.md", Defs: []ast.Definition{{Name: "f", Kind: ast.FileSpecDef, LoadType: "JSON list", FilePath: "x.json", Line: 2}}}
	if _, err := CompileDocument(fileDoc, CompileOptions{}); err == nil || !strings.Contains(err.Error(), "loader registry is required") {
		t.Fatalf("missing loader registry: err = %v", err)
	}

	specDoc := &ast.Document{
		Defs:  []ast.Definition{{Name: "limit", Kind: ast.ConstDef, Value: "3", SpecRef: &ast.Ref{Name: "NewLimit"}}},
		Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Alias: "x", Name: "Backing"}, With: []string{"limit"}}},
	}
	if _, err := CompileDocument(specDoc, CompileOptions{Resolver: failingDefinitionResolver{fakeResolver: hostResolver(), err: errors.New("boom")}}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("rule Spec error: err = %v", err)
	}

	fns, err := CompileDocument(specDoc, CompileOptions{Resolver: definitionSpecResolver{hostResolver()}})
	if err != nil {
		t.Fatal(err)
	}
	if got, n := fns["r"](toulmin.NewContext(), nil); got != 1 || n != 1 {
		t.Fatalf("derived Spec limit must be visible to the rule, got %v %v", got, n)
	}
}
