//ff:func feature=tango type=parser control=sequence
//ff:what TestCheckOrderedKoStruck — struck items take no number, as in the EN parser
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestCheckOrderedKoStruck(t *testing.T) {
	ok := []scan.Item{
		{Ordered: true, Index: 1, No: 1},
		{Ordered: true, Index: 2, No: 2, Struck: true, Children: []scan.Item{{Ordered: true, Index: 5, No: 3}}},
		{Ordered: true, Index: 2, No: 4},
	}
	if errs := checkOrderedKo(ok, "t.md"); len(errs) != 0 {
		t.Errorf("struck item counted: %v", errs)
	}
	bad := []scan.Item{
		{Ordered: true, Index: 1, No: 1},
		{Ordered: true, Index: 2, No: 2, Struck: true},
		{Ordered: true, Index: 3, No: 3},
	}
	errs := checkOrderedKo(bad, "t.md")
	if len(errs) != 1 || errs[0].Error() != "t.md:3: ordered list item numbered 3, expected 2" {
		t.Errorf("got %v", errs)
	}
}
