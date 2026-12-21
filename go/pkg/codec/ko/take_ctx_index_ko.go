//ff:func feature=tangdown type=parser control=sequence
//ff:what takeCtxIndexKo — consume one '["key"]' index of a ctx reference
package ko

import "strings"

// takeCtxIndexKo consumes one index ["key"] at the very start of s (no spaces):
// '[', a double-quoted key (takeQuotedKo), and ']'. It returns the key, the
// text after ']', and whether a well-formed index was found.
func takeCtxIndexKo(s string) (string, string, bool) {
	if !strings.HasPrefix(s, "[\"") {
		return "", s, false
	}
	key, rest, ok := takeQuotedKo(s[1:])
	if !ok || !strings.HasPrefix(rest, "]") {
		return "", s, false
	}
	return key, rest[1:], true
}
