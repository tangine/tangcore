//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what siblingIndentKo — indent of the first sibling of the list group a dropped line fell into
package ko

import "github.com/toulminhq/tangocore/go/pkg/codec/scan"

// siblingIndentKo returns the indent of the first item of the list group that
// a line at (no, indent) was dropped from: walking back over the flattened
// items before it, the group runs until an item shallower than the line (its
// parent) — the earliest item in that run is the group's first sibling. It
// returns indent itself when no such item precedes the line.
func siblingIndentKo(flat []scan.Item, no, indent int) int {
	base := indent
	for i := len(flat) - 1; i >= 0; i-- {
		it := flat[i]
		if it.No > no {
			continue
		}
		if it.Indent < indent {
			break
		}
		base = it.Indent
	}
	return base
}
