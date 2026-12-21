//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what takeNameWordKo — consume a leading unquoted name (letters, digits, '_', '-'; not starting with a digit or '-', not ending with '-')
package ko

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// takeNameWordKo consumes, after leading spaces/tabs, an unquoted name as used
// for do argument names and the do output name: one or more Unicode letters,
// digits, '_' or '-' (kebab-case, e.g. token-hash), not starting with a digit or
// '-'; trailing '-' is left in the rest. It returns the name, the rest, and
// whether a name was found.
func takeNameWordKo(s string) (name string, rest string, ok bool) {
	s = strings.TrimLeft(s, " \t")
	end := 0
	for end < len(s) {
		r, size := utf8.DecodeRuneInString(s[end:])
		if !(unicode.IsLetter(r) || r == '_' || (end > 0 && (unicode.IsDigit(r) || r == '-'))) {
			break
		}
		end += size
	}
	end = len(strings.TrimRight(s[:end], "-"))
	return s[:end], s[end:], end > 0
}
