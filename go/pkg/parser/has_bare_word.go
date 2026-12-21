//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what hasBareWord — report whether an item has one of the given keywords as a bare word
package parser

import "slices"

// hasBareWord reports whether one of kws is a bare word of text (bareWords)
// — anywhere in the item, not only where its statement form puts it.
func hasBareWord(text string, kws []string) bool {
	for _, w := range bareWords(text) {
		if slices.Contains(kws, w) {
			return true
		}
	}
	return false
}
