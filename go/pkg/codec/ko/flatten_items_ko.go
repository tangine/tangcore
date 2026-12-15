//ff:func feature=tango type=parser control=iteration dimension=1 pattern=recursive
//ff:what flattenItemsKo — list every item of a tree in source-line order
package ko

import "github.com/toulminhq/tangocore/go/pkg/codec/scan"

// flattenItemsKo lists every item of the tree (each followed by its
// descendants), which is source-line order.
func flattenItemsKo(items []scan.Item) []scan.Item {
	var out []scan.Item
	for _, it := range items {
		out = append(out, it)
		out = append(out, flattenItemsKo(it.Children)...)
	}
	return out
}
