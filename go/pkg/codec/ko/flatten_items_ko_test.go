//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFlattenItemsKo — pre-order flattening of an item tree
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestFlattenItemsKo(t *testing.T) {
	tree := []scan.Item{
		{No: 1, Children: []scan.Item{{No: 2, Children: []scan.Item{{No: 3}}}, {No: 4}}},
		{No: 5},
	}
	got := flattenItemsKo(tree)
	for i, it := range got {
		if it.No != i+1 {
			t.Fatalf("order = %v, want 1..5", got)
		}
	}
	if len(got) != 5 {
		t.Fatalf("len = %d, want 5", len(got))
	}
}
