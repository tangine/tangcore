//ff:func feature=tangdown type=parser control=selection
//ff:what listMarkerLikeKo — report whether a rejected line still looks like a list item
package ko

// listMarkerLikeKo reports whether trimmed (a line that is not a `- ` / `N. `
// item) still looks like one: a `*` or `+` bullet, a `-` not followed by a
// space (`-x`, `-<tab>`, `---`), or a number followed by `)` or by `.` without a
// space. It mirrors the EN parser's isListMarkerLike.
func listMarkerLikeKo(trimmed string) bool {
	switch {
	case trimmed == "":
		return false
	case trimmed[0] == '-':
		return true
	case trimmed[0] == '*' || trimmed[0] == '+':
		return len(trimmed) == 1 || trimmed[1] == ' ' || trimmed[1] == '\t'
	default:
		n := asciiDigitsLenKo(trimmed)
		return n > 0 && n < len(trimmed) && (trimmed[n] == ')' || trimmed[n] == '.')
	}
}
