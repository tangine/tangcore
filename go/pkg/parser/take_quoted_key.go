//ff:func feature=tangdown type=parser control=sequence
//ff:what takeQuotedKey — consume a leading double-quoted literal (ctx key or string argument)
package parser

import "strings"

// takeQuotedKey consumes a leading double-quoted literal (a ctx key in ctx["…"]
// or a string do argument) from s after trimming leading spaces/tabs,
// returning the text between the quotes, the remaining text, and whether a
// well-formed literal was found. There are no escapes: the literal ends at the
// next '"', so it cannot contain a double quote.
func takeQuotedKey(s string) (key string, rest string, ok bool) {
	s = trimStart(s)
	if !strings.HasPrefix(s, "\"") {
		return "", s, false
	}
	end := strings.Index(s[1:], "\"")
	if end < 0 {
		return "", s, false
	}
	return s[1 : 1+end], s[1+end+1:], true
}
