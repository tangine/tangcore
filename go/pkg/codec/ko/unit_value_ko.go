//ff:func feature=tangdown type=parser control=sequence
//ff:what unitValueKo — read a number token as a weight or force in [0, 1] with at most four decimals
package ko

import "github.com/tangine/tangcore/go/pkg/diag"

// unitValueKo reads a number token as a 가중치/세기 value (parseUnitDecimalKo:
// [0, 1], at most four decimal places); the whole token must be the value.
func unitValueKo(t tokKo, keyword string, line int, path string) (float64, error) {
	v, rest, err := parseUnitDecimalKo(t.Text, keyword, line, path)
	if err == nil && rest != "" {
		err = errAtKo(path, line, diag.CodeNumber, "invalid %s value %q", keyword, t.Text)
	}
	return v, err
}
