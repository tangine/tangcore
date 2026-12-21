//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what canonicalIntervalKo — report whether a token is a clock time or an ASCII EN-canonical interval
package ko

import "strings"

// canonicalIntervalKo reports whether raw may pass through untranslated: a
// clock time `H:MM` / `HH:MM`, or an ASCII interval that starts with a digit
// and holds only letters, digits, and dots (`30s`, `1h30m`, `500ms`, `1hour` —
// the EN canonical spelling, whose duration check is locale-neutral and left
// to validation). A token with Korean or other text is not an interval.
func canonicalIntervalKo(raw string) bool {
	if h, m, ok := strings.Cut(raw, ":"); ok {
		return isDigitsKo(h) && len(h) <= 2 && isDigitsKo(m) && len(m) == 2
	}
	if raw == "" || raw[0] < '0' || raw[0] > '9' {
		return false
	}
	for _, r := range raw {
		if !(r == '.' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return false
		}
	}
	return true
}
