//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestBuildAliasImportsChecking — checking aliases join the import set; a TANGDOWN-package alias takes the registry's path
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBuildAliasImportsChecking(t *testing.T) {
	doc := &ast.Document{
		Sees:  []ast.See{{Alias: "gate", Package: "../gate"}, {Alias: "nlp", Package: "mail/nlp"}},
		Cases: []ast.Case{{Name: "outer", Nodes: []ast.Node{{Name: "n", Checking: &ast.Ref{Alias: "gate", Name: "can pass"}}}}},
		Rules: []ast.InlineRule{{Name: "h", Using: &ast.Ref{Alias: "nlp", Name: "f"}}},
	}
	got := buildAliasImports(doc, map[string]string{"gate": "example.com/m/gate"})
	want := []importSpec{{Alias: "gate", Path: "example.com/m/gate"}, {Alias: "nlp", Path: "mail/nlp"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
