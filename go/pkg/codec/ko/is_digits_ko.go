//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what isDigitsKo — report whether s is a non-empty run of ASCII digits
package ko

// isDigitsKo reports whether s is one or more ASCII digits.
func isDigitsKo(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}
