//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckStructFieldIdents — fields of one struct colliding as exported Go fields; nameless fields skipped
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckStructFieldIdents(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Defs: []ast.Definition{{Name: "s", Kind: ast.StructDef, Fields: []ast.Field{
		{Name: "first name", Line: 2}, {Name: "firstName", Line: 3}, {Name: "中", Line: 4},
	}}}}
	errs := checkStructFieldIdents(doc)
	want := `x.geul:3: definition "s": field "firstName" becomes Go identifier "FirstName", colliding with field "first name"`
	if len(errs) != 1 || errs[0].Error() != want {
		t.Fatalf("got %v", errs)
	}
}
