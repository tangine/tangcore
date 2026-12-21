//ff:func feature=tangdown type=parser control=selection
//ff:what translateGlobClassItem — turns one item of a [...] set (an escape, a [:class:], a plain rune) into a regexp set item
package tgignore

import (
	"regexp"
	"unicode/utf8"
)

// translateGlobClassItem translates the set item at byte j of glob and
// returns it with the bytes it consumed.
func translateGlobClassItem(glob string, j int) (string, int) {
	switch glob[j] {
	case '\\':
		if j+1 >= len(glob) {
			return `\\`, 1
		}
		r, n := utf8.DecodeRuneInString(glob[j+1:])
		return regexp.QuoteMeta(string(r)), 1 + n
	case '[':
		return translatePosixClass(glob, j)
	default:
		r, n := utf8.DecodeRuneInString(glob[j:])
		return string(r), n
	}
}
