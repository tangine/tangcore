//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what asciiIdentLenKo — length of the leading ASCII identifier run ([A-Za-z0-9_]) of s
package ko

// asciiIdentLenKo returns the byte length of the leading run of ASCII letters,
// digits, and underscores in s (0 when s does not start with one).
func asciiIdentLenKo(s string) int {
	n := 0
	for n < len(s) {
		c := s[n]
		if !(c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			break
		}
		n++
	}
	return n
}
