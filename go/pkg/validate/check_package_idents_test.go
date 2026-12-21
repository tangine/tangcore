//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestCheckPackageIdents — collisions across definitions, cases, endpoints, internals and reserved names
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckPackageIdents(t *testing.T) {
	doc := &ast.Document{
		Path:      "x.geul",
		Defs:      []ast.Definition{{Name: "on c 0", Kind: ast.ConstDef, Line: 1}, {Name: "nil", Kind: ast.ConstDef, Line: 2}, {Name: "c graph", Kind: ast.ConstDef, Line: 3}},
		Cases:     []ast.Case{{Name: "c", Line: 4}},
		Provides:  []ast.Endpoint{{Name: "checking c", Line: 5}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "c", Line: 6}},
	}
	want := []string{
		`x.geul:2: definition "nil" becomes Go identifier "nil", colliding with predeclared identifier "nil"`,
		`x.geul:4: case "c" becomes Go identifier "cGraph", colliding with definition "c graph"`,
		`x.geul:5: endpoint "checking c" becomes Go identifier "CheckingC", colliding with case "c"`,
		`x.geul:6: internal entry #1 becomes Go identifier "onC0", colliding with definition "on c 0"`,
	}
	errs := checkPackageIdents(doc)
	if len(errs) != len(want) {
		t.Fatalf("got %v", errs)
	}
	for i, w := range want {
		if errs[i].Error() != w {
			t.Errorf("err %d = %s, want %s", i, errs[i], w)
		}
	}
}
