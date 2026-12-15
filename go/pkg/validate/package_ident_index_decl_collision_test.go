//ff:func feature=tango type=validator control=sequence
//ff:what TestPackageIdentIndexDeclCollision — reserved, new and redeclared names pass; equal to an earlier declaration or import collides
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestPackageIdentIndexDeclCollision(t *testing.T) {
	x := newPackageIdentIndex()
	x.record("a.md", nil,
		[]goIdentEntry{{Ident: "Pay", Owner: `endpoint "pay"`, At: ast.Span{Line: 5}}},
		[]goIdentEntry{{Ident: "bank", Owner: `See alias "bank"`, At: ast.Span{Line: 2}}})
	reserved := map[string]bool{"Pay": true}
	if err := x.declCollision("b.md", reserved, goIdentEntry{Ident: "Pay", Owner: `rule "Pay"`}); err != nil {
		t.Errorf("reserved in its own document = %v", err)
	}
	if err := x.declCollision("b.md", nil, goIdentEntry{Ident: "Ship", Owner: `endpoint "ship"`}); err != nil {
		t.Errorf("new name = %v", err)
	}
	if err := x.declCollision("b.md", nil, goIdentEntry{Ident: "Pay", Owner: `endpoint "pay"`}); err != nil {
		t.Errorf("redeclaration (TGV-030's) = %v", err)
	}
	err := x.declCollision("b.md", nil, goIdentEntry{Ident: "Pay", Owner: `endpoint "Pay"`, At: ast.Span{Line: 9}})
	if err == nil || !strings.Contains(err.Error(), `b.md:9: endpoint "Pay" becomes Go identifier "Pay", colliding with endpoint "pay" of a.md`) {
		t.Errorf("declaration vs declaration = %v", err)
	}
	err = x.declCollision("b.md", nil, goIdentEntry{Ident: "bank", Owner: `rule "bank"`, At: ast.Span{Line: 3}})
	if err == nil || !strings.Contains(err.Error(), `rule "bank" becomes Go identifier "bank", colliding with See alias "bank" of a.md`) {
		t.Errorf("declaration vs import = %v", err)
	}
}
