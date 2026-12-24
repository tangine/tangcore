//ff:func feature=tangdown type=validator control=sequence
//ff:what TestIdentCollisionDiags — two documents of a package whose names fold to one Go identifier give TGV-025 at the later one; distinct names give nothing
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestIdentCollisionDiags(t *testing.T) {
	a := &packageDoc{Path: "app/a.md", AST: &ast.Document{Path: "app/a.md", Subject: "a", Provides: []ast.Endpoint{{Name: "pay now", Line: 3}}}}
	b := &packageDoc{Path: "app/b.md", AST: &ast.Document{Path: "app/b.md", Subject: "b", Provides: []ast.Endpoint{{Name: "Pay now", Line: 6}}}}
	out := identCollisionDiags(&tangdownPackage{Docs: []*packageDoc{a, b}})
	if len(out) != 1 || out[0].Code != diag.CodeIdentCollision || out[0].File != "app/b.md" || out[0].Pos.Line != 6 ||
		out[0].Message != `endpoint "Pay now" becomes Go identifier "PayNow", colliding with endpoint "pay now" of app/a.md` {
		t.Fatalf("diags = %v", out)
	}
	if out := identCollisionDiags(&tangdownPackage{Docs: []*packageDoc{a}}); len(out) != 0 {
		t.Fatalf("one document = %v", out)
	}
}
