//ff:func feature=tangdown type=parser control=selection
//ff:what percentNumberKo — report whether the token after 확신 is a number that is no unsigned integer percent
package ko

import "strings"

// percentNumberKo reports whether toks[i], the token after 확신, is a number
// written as a percent but not an integer 0..100 — signed or with a fraction
// (-5%, 7.5%, 7.5 %): a percent out of range (TGP-016, as the EN parser),
// not a missing one.
func percentNumberKo(toks []tokKo, i int) bool {
	if i >= len(toks) {
		return false
	}
	t := toks[i]
	digits, pct := strings.CutSuffix(t.Text, "%")
	switch {
	case t.Kind == tkWordKo && pct:
		return isNumberKo(digits) && !isDigitsKo(digits)
	case t.Kind == tkNumberKo:
		return !isDigitsKo(t.Text) && wordAtKo(toks, i+1) == "%"
	default:
		return false
	}
}
