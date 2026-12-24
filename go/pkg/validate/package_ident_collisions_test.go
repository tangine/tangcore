//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestPackageIdentCollisions — cross-document identifier collisions are TGV-025 at the later document; repeats and in-document collisions are left to TGV-030 and Diagnose
package validate

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestPackageIdentCollisions(t *testing.T) {
	if got := PackageIdentCollisions(nil); len(got) != 0 {
		t.Fatalf("no documents = %v", got)
	}
	a := &ast.Document{Path: "a.md", Subject: "order",
		Cases:     []ast.Case{{Name: "can pay", Line: 3}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Line: 9}}}
	b := &ast.Document{Path: "b.md", Subject: "Order",
		Cases:     []ast.Case{{Name: "can pay", Line: 4}, {Name: "Can pay", Line: 5}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Line: 8}}}
	var got []string
	for _, d := range PackageIdentCollisions([]*ast.Document{a, b}) {
		got = append(got, d.Code+" "+diag.List{d}.Error())
	}
	want := []string{
		`TGV-025 b.md:5: case "Can pay" becomes Go identifier "newCanPayGraph", colliding with case "can pay" of a.md`,
		`TGV-025 b.md:8: internal entry #1 becomes Go identifier "onOrderStart0", colliding with internal entry #1 of a.md`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
