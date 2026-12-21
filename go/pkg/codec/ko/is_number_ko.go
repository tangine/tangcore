//ff:func feature=tangdown type=parser control=sequence
//ff:what isNumberKo — report whether a bare word is a decimal number (650, 0.5, -1.5e3)
package ko

import "strconv"

// isNumberKo reports whether s is a decimal number: an optional '-', a digit,
// and the rest readable by strconv.ParseFloat (650, 0.5, -1.5e3). JSON's
// stricter rules are checked where a number is used.
func isNumberKo(s string) bool {
	d := s
	if len(d) > 1 && d[0] == '-' {
		d = d[1:]
	}
	if d == "" || d[0] < '0' || d[0] > '9' {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}
