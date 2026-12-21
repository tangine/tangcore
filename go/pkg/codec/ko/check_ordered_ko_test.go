//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCheckOrderedKo — ordered numbering gaps reported at each item, per sibling list
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestCheckOrderedKo(t *testing.T) {
	items := []scan.Item{
		{Ordered: true, Index: 1, No: 1, Children: []scan.Item{{Ordered: true, Index: 2, No: 2}}},
		{Ordered: false, No: 3},
		{Ordered: true, Index: 3, No: 4},
	}
	errs := checkOrderedKo(items, "t.md")
	want := []string{
		"t.md:2: ordered list item numbered 2, expected 1",
		"t.md:4: ordered list item numbered 3, expected 2",
	}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want %v", errs, want)
	}
	for i, e := range errs {
		if e.Error() != want[i] {
			t.Errorf("errs[%d] = %q, want %q", i, e, want[i])
		}
	}
}
