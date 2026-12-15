//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckCaseLocalIdents — node variable collisions, reserved names and shadowing, per case
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckCaseLocalIdents(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{
		{Name: "a b", Line: 1}, {Name: "aB", Line: 2}, {Name: "for", Line: 3}, {Name: "中", Line: 4},
	}}}}
	errs := checkCaseLocalIdents(doc, nil)
	if len(errs) != 2 {
		t.Fatalf("got %v", errs)
	}
	if got := errs[0].Error(); got != `x.geul:2: case "c": node "aB" becomes Go identifier "aB", colliding with node "a b"` {
		t.Fatalf("got %s", got)
	}
}
