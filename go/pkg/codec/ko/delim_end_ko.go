//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what delimEndKo — offset just past the bracket closing s[0] ({…} or […]), JSON strings respected
package ko

// delimEndKo returns the offset just past the bracket that closes the one
// opening s (s[0] is '{' or '['), counting nested brackets of the same pair
// and skipping "…" JSON strings (with backslash escapes) and backtick names,
// or -1 when it is never closed.
func delimEndKo(s string) int {
	closer := byte('}')
	if s[0] == '[' {
		closer = ']'
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"', '`':
			i = skipQuotedKo(s, i)
		case s[0]:
			depth++
		case closer:
			depth--
		}
		if depth == 0 {
			return i + 1
		}
	}
	return -1
}
