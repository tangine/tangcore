//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what indexOutsideQuotesKo — byte offset of the first kw outside backtick names and "…" strings
package ko

import "strings"

// indexOutsideQuotesKo returns the byte offset of the first occurrence of kw in
// s that lies outside every backtick name (`…`) and JSON string ("…", with
// backslash escapes), or -1. A keyword spelled inside a name or a string value
// (`마다`, "뜻한다") is data, never the statement's keyword.
func indexOutsideQuotesKo(s, kw string) int {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\':
			i++
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
		case c == '"' || c == '`':
			quote = c
		case strings.HasPrefix(s[i:], kw):
			return i
		}
	}
	return -1
}
