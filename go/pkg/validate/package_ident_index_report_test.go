//ff:func feature=tangdown type=validator control=sequence
//ff:what TestPackageIdentIndexReport — the first collision of an owner pair is a TGV-025 at the later entry; the same pair again is nil
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestPackageIdentIndexReport(t *testing.T) {
	x := newPackageIdentIndex()
	prev := packageIdent{Entry: goIdentEntry{Ident: "cGraph", Owner: `case "c"`, At: ast.Span{Line: 2}}, Path: "a.md"}
	e := goIdentEntry{Ident: "cGraph", Owner: `definition "c graph"`, At: ast.Span{Line: 7}}
	err := x.report("b.md", e, prev)
	l, ok := err.(diag.List)
	if !ok || len(l) != 1 || l[0].Code != diag.CodeIdentCollision || l[0].File != "b.md" || l[0].Line != 7 ||
		l[0].Message != `definition "c graph" becomes Go identifier "cGraph", colliding with case "c" of a.md` {
		t.Fatalf("report = %v", err)
	}
	if err := x.report("b.md", e, prev); err != nil {
		t.Fatalf("same pair again = %v", err)
	}
}
