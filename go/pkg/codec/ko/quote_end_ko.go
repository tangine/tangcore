//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what quoteEndKo — offset just past the quote closing s[0] ("…" with escapes, or `…`)
package ko

// quoteEndKo returns the offset just past the quote that closes the one
// opening s (s[0] is '"' or '`'), or -1 when it is never closed. A JSON string
// honours backslash escapes; a backtick name has none.
func quoteEndKo(s string) int {
	for i := 1; i < len(s); i++ {
		switch {
		case s[0] == '"' && s[i] == '\\':
			i++
		case s[i] == s[0]:
			return i + 1
		}
	}
	return -1
}
