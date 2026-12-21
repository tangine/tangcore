//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseCheckingQualified — checking/qualified node clauses, not used by the spec's three examples
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseCheckingQualified exercises "checking `case`" verdict composition
// and "qualified <float>" clauses, neither of which appear in the spec's
// three worked examples.
func TestParseCheckingQualified(t *testing.T) {
	src := "" +
		"## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `inner`\n" +
		"  1. `a` is a general rule\n\n" +
		"- in case of `outer`\n" +
		"  1. `b` is a general rule using `svc`.`check` qualified 0.8\n" +
		"  2. `c` is a general rule checking `inner`\n"
	doc, err := ParseSource(src, "checking_qualified.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	if len(doc.Cases) != 2 {
		t.Fatalf("len(Cases) = %d, want 2", len(doc.Cases))
	}
	outer := doc.Cases[1]
	if len(outer.Nodes) != 2 {
		t.Fatalf("outer.Nodes = %+v, want 2", outer.Nodes)
	}
	b := outer.Nodes[0]
	if b.Qualified == nil || *b.Qualified != 0.8 {
		t.Errorf("b.Qualified = %v, want 0.8", b.Qualified)
	}
	c := outer.Nodes[1]
	if c.Checking == nil || c.Checking.Name != "inner" || c.Role != ast.GeneralRule {
		t.Errorf("c = %+v, want checking 'inner'", c)
	}
}
