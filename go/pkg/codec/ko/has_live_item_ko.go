//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what hasLiveItemKo — report whether a sibling list holds a non-struck item
package ko

import "github.com/toulminhq/tangocore/go/pkg/codec/scan"

// hasLiveItemKo reports whether items holds at least one non-struck item.
func hasLiveItemKo(items []scan.Item) bool {
	for _, it := range items {
		if !it.Struck {
			return true
		}
	}
	return false
}
