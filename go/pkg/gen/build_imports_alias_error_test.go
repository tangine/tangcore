//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestBuildImportsTangdownAlias — docImports appends the alias imports, a TANGDOWN-package alias by gc.Imports
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBuildImportsTangdownAlias(t *testing.T) {
	doc := &ast.Document{
		Sees:  []ast.See{{Alias: "gate", Package: "gate"}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "n", Checking: &ast.Ref{Alias: "gate", Name: "x"}}}}},
	}
	specs := docImports(&genContext{Doc: doc, Imports: map[string]string{"gate": "example.com/m/gate"}})
	if len(specs) != 2 || specs[1] != (importSpec{Alias: "gate", Path: "example.com/m/gate"}) {
		t.Fatalf("specs = %+v", specs)
	}
}
