//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestSortDiags — sortDiags orders by path, then line, then column, keeping the order of equal positions
package tangocli

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestSortDiags sorts diagnostics that differ by path, by line and by column,
// and two at the same position that must keep their order.
func TestSortDiags(t *testing.T) {
	l := diag.List{
		{Path: "b.md", Pos: diag.Pos{Line: 1, Col: 1}, Message: "b1"},
		{Path: "a.md", Pos: diag.Pos{Line: 2, Col: 5}, Message: "a2:5"},
		{Path: "a.md", Pos: diag.Pos{Line: 2, Col: 3}, Message: "a2:3 first"},
		{Path: "a.md", Pos: diag.Pos{Line: 2, Col: 3}, Message: "a2:3 second"},
		{Path: "a.md", Pos: diag.Pos{Line: 1, Col: 9}, Message: "a1"},
	}
	sortDiags(l)
	want := []string{"a1", "a2:3 first", "a2:3 second", "a2:5", "b1"}
	for i, m := range want {
		if l[i].Message != m {
			t.Errorf("l[%d] = %q, want %q", i, l[i].Message, m)
		}
	}
}
