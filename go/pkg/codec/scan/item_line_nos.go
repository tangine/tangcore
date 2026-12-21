//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=recursive
//ff:what itemLineNos — collect the line numbers of every item in a tree into a set
package scan

// itemLineNos adds the line number of every item in items, recursively through
// Children, to seen.
func itemLineNos(items []Item, seen map[int]bool) {
	for _, it := range items {
		seen[it.No] = true
		itemLineNos(it.Children, seen)
	}
}
