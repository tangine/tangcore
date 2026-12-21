//ff:func feature=tangdown type=validator control=sequence
//ff:what TestPackageIdentIndexImportCollision — an import equal to an earlier declaration collides; equal to an earlier import or new does not
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestPackageIdentIndexImportCollision(t *testing.T) {
	x := newPackageIdentIndex()
	x.record("a.md", nil, []goIdentEntry{{Ident: "fmt", Owner: `rule "fmt"`, At: ast.Span{Line: 4}}}, []goIdentEntry{{Ident: "bank", Owner: `See alias "bank"`, At: ast.Span{Line: 2}}})
	if err := x.importCollision("b.md", goIdentEntry{Ident: "bank", Owner: `See alias "bank"`, At: ast.Span{Line: 3}}); err != nil {
		t.Errorf("same import in two files = %v", err)
	}
	if err := x.importCollision("b.md", goIdentEntry{Ident: "auth", Owner: `See alias "auth"`, At: ast.Span{Line: 3}}); err != nil {
		t.Errorf("new import = %v", err)
	}
	err := x.importCollision("b.md", goIdentEntry{Ident: "fmt", Owner: `import "fmt"`})
	if err == nil || !strings.Contains(err.Error(), `import "fmt" becomes Go identifier "fmt", colliding with rule "fmt" of a.md`) {
		t.Errorf("import vs declaration = %v", err)
	}
}
