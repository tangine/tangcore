//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what asciiDigitsLenKo — length of the leading ASCII digit run of s
package ko

// asciiDigitsLenKo returns the byte length of the leading run of ASCII digits
// in s.
func asciiDigitsLenKo(s string) int {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return n
}
