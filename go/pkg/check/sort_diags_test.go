//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestSortDiags — sortDiags orders by path, then line, then column, keeping the order of equal positions
package check

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestSortDiags sorts diagnostics that differ by path, by line and by column,
// and two at the same position that must keep their order.
func TestSortDiags(t *testing.T) {
	l := diag.List{
		{Pos: diagnostic.Pos{File: "b.md", Line: 1, Col: 1}, Message: "b1"},
		{Pos: diagnostic.Pos{File: "a.md", Line: 2, Col: 5}, Message: "a2:5"},
		{Pos: diagnostic.Pos{File: "a.md", Line: 2, Col: 3}, Message: "a2:3 first"},
		{Pos: diagnostic.Pos{File: "a.md", Line: 2, Col: 3}, Message: "a2:3 second"},
		{Pos: diagnostic.Pos{File: "a.md", Line: 1, Col: 9}, Message: "a1"},
	}
	sortDiags(l)
	want := []string{"a1", "a2:3 first", "a2:3 second", "a2:5", "b1"}
	for i, m := range want {
		if l[i].Message != m {
			t.Errorf("l[%d] = %q, want %q", i, l[i].Message, m)
		}
	}
}
