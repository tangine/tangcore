//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what takeOnceKo — consume a leading 한 번만 (or the attached 한번만) of a do statement
package ko

import "strings"

// takeOnceKo consumes a leading 한 번만 — or its attached spelling 한번만 — from s
// (after spaces/tabs), returning the remaining text and whether it was present.
// The keyword must end at a word boundary (space, tab, '{', '`', or end).
func takeOnceKo(s string) (string, bool) {
	s = strings.TrimLeft(s, " \t")
	for _, kw := range []string{"한 번만", "한번만"} {
		r, ok := strings.CutPrefix(s, kw)
		if ok && (r == "" || strings.ContainsRune(" \t{`", rune(r[0]))) {
			return r, true
		}
	}
	return s, false
}
