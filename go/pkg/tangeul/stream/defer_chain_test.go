//ff:func feature=tangdown type=util control=sequence
//ff:what TestDeferChain — the chain head gets one Chain slot per node, filled by name
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDeferChain fills known names at once and a forward one after the walk.
func TestDeferChain(t *testing.T) {
	d := newDec(testWire)
	d.ast.Cases = []ast.Case{{Supersedes: []ast.Supersede{{}}}}
	d.nodeName[1], d.nodeName[2] = "a", "b"
	deferChain(d, 0, 0, []tangine.TID{1, 2, 3})
	d.nodeName[3] = "c"
	if err := applyLateNames(d); err != nil {
		t.Fatal(err)
	}
	if got := d.ast.Cases[0].Supersedes[0].Chain; !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("Chain = %v", got)
	}
}
