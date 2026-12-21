//ff:func feature=tangdown type=util control=sequence
//ff:what TestSupersedeAt — appends a supersede edge with known names now and forward names later
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestSupersedeAt appends at the end of the case and fills names by Edge Id.
func TestSupersedeAt(t *testing.T) {
	d := newDec(testWire)
	d.ast.Cases = []ast.Case{{Supersedes: []ast.Supersede{{}}}}
	d.nodeName[1] = "a"
	if si := supersedeAt(d, 0, 1, 2); si != 1 {
		t.Fatalf("si = %d, want 1", si)
	}
	d.nodeName[2] = "b"
	if err := applyLateNames(d); err != nil {
		t.Fatal(err)
	}
	if s := d.ast.Cases[0].Supersedes[1]; s.Superseder != "a" || s.Superseded != "b" {
		t.Fatalf("got %+v", s)
	}
}
