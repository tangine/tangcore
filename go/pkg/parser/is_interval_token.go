//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what isIntervalToken — report whether an every interval has the shape of a clock time or an ASCII duration token
package parser

import "strings"

// isIntervalToken reports whether raw has the shape of an every interval, as
// KO accepts it untranslated: a clock time `H:MM` / `HH:MM`, or one ASCII
// token that starts with a digit and holds only letters, digits and dots
// (`30s`, `1h30m`, `500ms`). Whether the token is a positive duration is
// Validate's call (TGV-012); anything else — words, spaces, other scripts —
// is not an interval.
func isIntervalToken(raw string) bool {
	if h, m, ok := strings.Cut(raw, ":"); ok {
		const digits = "0123456789"
		return h != "" && len(h) <= 2 && strings.Trim(h, digits) == "" && len(m) == 2 && strings.Trim(m, digits) == ""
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
