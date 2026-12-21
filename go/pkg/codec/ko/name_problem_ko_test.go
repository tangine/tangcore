//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNameProblemKo — EN-parity name rules: empty, UTF-8, control, padding, consecutive spaces
package ko

import (
	"testing"
)

func TestNameProblemKo(t *testing.T) {
	cases := map[string]string{
		"금액":     "",
		"큰 금액":   "",
		"":       "empty name",
		"a\xffb": "invalid UTF-8",
		"a\tb":   "control character in name",
		" a":     "leading or trailing whitespace in name",
		"a　":     "leading or trailing whitespace in name",
		"a  b":   "consecutive spaces in name",
	}
	for in, want := range cases {
		if got := nameProblemKo(in); got != want {
			t.Errorf("nameProblemKo(%q) = %q, want %q", in, got, want)
		}
	}
}
