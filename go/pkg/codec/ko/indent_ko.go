//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what indentKo — leading whitespace width of a line (space 1, tab 4), as the scanner counts it
package ko

// indentKo counts the leading whitespace width of text, a space as 1 and a tab
// as 4 — the same measure the scanner stores in Item.Indent.
func indentKo(text string) int {
	w := 0
	for _, ch := range text {
		switch ch {
		case ' ':
			w++
		case '\t':
			w += 4
		default:
			return w
		}
	}
	return w
}
