//ff:func feature=tangdown type=parser control=sequence
//ff:what takeCtxIndex — consume one '["key"]' index of a ctx reference
package parser

import "strings"

// takeCtxIndex consumes one index ["key"] at the very start of s (no spaces):
// '[', a double-quoted key (takeQuotedKey), and ']'. It returns the key, the
// text after ']', and whether a well-formed index was found.
func takeCtxIndex(s string) (string, string, bool) {
	if !strings.HasPrefix(s, "[\"") {
		return "", s, false
	}
	key, rest, ok := takeQuotedKey(s[1:])
	if !ok || !strings.HasPrefix(rest, "]") {
		return "", s, false
	}
	return key, rest[1:], true
}
