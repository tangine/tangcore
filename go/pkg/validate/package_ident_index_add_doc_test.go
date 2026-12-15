//ff:func feature=tango type=validator control=sequence
//ff:what TestPackageIdentIndexAddDoc — a document's declarations and imports are checked against earlier documents', then recorded
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestPackageIdentIndexAddDoc(t *testing.T) {
	x := newPackageIdentIndex()
	a := &ast.Document{Path: "a.md", Subject: "a",
		Sees:     []ast.See{{Alias: "bank", Package: "x/bank", Line: 2}},
		Rules:    []ast.InlineRule{{Name: "pay", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 3}, {Name: "nil", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 4}},
		Defs:     []ast.Definition{{Name: "pay", Kind: ast.ConstDef, Value: "1", Line: 4}},
		Provides: []ast.Endpoint{{Name: "pay", Line: 5}}}
	if errs := x.addDoc(a); len(errs) != 0 {
		t.Fatalf("first document = %v", errs)
	}
	b := &ast.Document{Path: "b.md", Subject: "b",
		Sees:     []ast.See{{Alias: "pay", Package: "x/pay", Line: 3}},
		Rules:    []ast.InlineRule{{Name: "bank", Using: &ast.Ref{Alias: "check", Name: "F"}, Line: 4}},
		Defs:     []ast.Definition{{Name: "bank", Kind: ast.ConstDef, Value: "1", Line: 5}},
		Provides: []ast.Endpoint{{Name: "Pay", Line: 7}}}
	errs := x.addDoc(b)
	if len(errs) != 3 ||
		!strings.Contains(errs[0].Error(), `b.md:5: definition "bank" becomes Go identifier "bank", colliding with See alias "bank" of a.md`) ||
		!strings.Contains(errs[1].Error(), `b.md:7: endpoint "Pay" becomes Go identifier "Pay", colliding with endpoint "pay" of a.md`) ||
		!strings.Contains(errs[2].Error(), `b.md:3: See alias "pay" becomes Go identifier "pay", colliding with definition "pay" of a.md`) {
		t.Fatalf("second document = %v", errs)
	}
	if _, held := x.decls["nil"]; held {
		t.Error("a's host rule `nil` declares no Go identifier and must not be recorded")
	}
}
