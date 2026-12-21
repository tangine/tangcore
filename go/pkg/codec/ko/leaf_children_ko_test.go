//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestLeafChildrenKo — every live body child must be a leaf; struck children are skipped
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestLeafChildrenKo(t *testing.T) {
	grand := []scan.Item{{Text: "x", No: 9}}
	children := []scan.Item{
		{Text: "a", No: 2},
		{Text: "b", No: 3, Children: grand},
		{Text: "c", No: 4, Struck: true, Children: grand},
	}
	var got []string
	for _, e := range leafChildrenKo(children, "t.md") {
		if e != nil {
			got = append(got, e.Error())
		}
	}
	want := `t.md:9: unexpected nested item "x": the statement at line 3 ("b") takes no nested items`
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %q, want [%q]", got, want)
	}
}
