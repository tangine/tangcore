//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckNamelessNames — only identifier-bearing kinds with a non-empty nameless name are reported
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckNamelessNames(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Package: "p", Subject: "中", Cases: []ast.Case{{Name: "", Nodes: []ast.Node{{Name: "😀", Line: 2}, {Name: "ok"}}}}}
	errs := checkNamelessNames(doc)
	want := `x.geul:2: node name "😀" has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving "_"`
	if len(errs) != 1 || errs[0].Error() != want {
		t.Fatalf("got %v", errs)
	}
}
