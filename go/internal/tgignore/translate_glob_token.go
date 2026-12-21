//ff:func feature=tangdown type=parser control=selection
//ff:what translateGlobToken — turns the glob token at i into a regexp piece and returns the bytes it consumed
package tgignore

import (
	"errors"
	"regexp"
	"unicode/utf8"
)

// translateGlobToken translates the token of glob at byte i: *, ?, a [...]
// class, a backslash escape or a literal rune. A trailing backslash is an
// error (the pattern matches nothing).
func translateGlobToken(glob string, i int) (string, int, error) {
	switch glob[i] {
	case '*':
		return "[^/]*", 1, nil
	case '?':
		return "[^/]", 1, nil
	case '[':
		return translateGlobClass(glob, i)
	case '\\':
		if i+1 >= len(glob) {
			return "", 0, errors.New("trailing backslash in .tgignore pattern")
		}
		r, n := utf8.DecodeRuneInString(glob[i+1:])
		return regexp.QuoteMeta(string(r)), 1 + n, nil
	default:
		r, n := utf8.DecodeRuneInString(glob[i:])
		return regexp.QuoteMeta(string(r)), n, nil
	}
}
