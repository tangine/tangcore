//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestListSort — Sort orders by line then column and is stable
package diag

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestListSort(t *testing.T) {
	l := List{
		{Code: "c", Pos: diagnostic.Pos{Line: 2, Col: 5}},
		{Code: "a", Pos: diagnostic.Pos{Line: 1}},
		{Code: "b", Pos: diagnostic.Pos{Line: 2, Col: 1}},
		{Code: "d", Pos: diagnostic.Pos{Line: 2, Col: 5}},
	}
	l.Sort()
	got := ""
	for _, d := range l {
		got += d.Code
	}
	if got != "abcd" {
		t.Fatalf("order = %q", got)
	}
}
