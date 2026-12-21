//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what hasConsecutiveSpace — whether a string holds two whitespace runes in a row
package validate

import "unicode"

// hasConsecutiveSpace reports whether s contains two adjacent whitespace
// runes.
func hasConsecutiveSpace(s string) bool {
	prev := false
	for _, r := range s {
		cur := unicode.IsSpace(r)
		if cur && prev {
			return true
		}
		prev = cur
	}
	return false
}
