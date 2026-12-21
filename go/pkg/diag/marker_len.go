//ff:func feature=tangdown type=util control=sequence
//ff:what markerLen — byte length of a leading `- ` or `N. ` list marker and the blanks after it
package diag

import "strings"

// markerLen returns the length of a leading list marker of s — `- ` or digits
// followed by `. ` — together with the blanks after it, or 0 when s does not
// start with one.
func markerLen(s string) int {
	rest := s
	if r, ok := strings.CutPrefix(s, "-"); ok {
		rest = r
	} else {
		rest = strings.TrimLeft(s, "0123456789")
		if len(rest) == len(s) {
			return 0
		}
		r, ok := strings.CutPrefix(rest, ".")
		if !ok {
			return 0
		}
		rest = r
	}
	after := strings.TrimLeft(rest, " \t")
	if len(after) == len(rest) {
		return 0
	}
	return len(s) - len(after)
}
