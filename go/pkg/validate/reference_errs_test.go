//ff:func feature=tango type=validator control=sequence
//ff:what TestReferenceErrs — collects dangling references but not cycles
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestReferenceErrs(t *testing.T) {
	doc := &ast.Document{
		Path:  "d.md",
		Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Name: "f"}}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}}, Attacks: []ast.Attack{{Attacker: "a", Target: "a", Line: 2}}}},
	}
	if errs := referenceErrs(doc, nil); len(errs) != 0 {
		t.Fatalf("a self-attack is not a reference error: %v", errs)
	}
	doc.Cases[0].Attacks[0].Target = "ghost"
	if errs := referenceErrs(doc, nil); len(errs) != 1 {
		t.Fatalf("want 1 error, got %v", errs)
	}
}
