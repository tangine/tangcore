//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestNameFormProblem — each malformation in priority order, and a clean name
package validate

import "testing"

func TestNameFormProblem(t *testing.T) {
	for in, want := range map[string]string{
		"":       "is empty",
		"a\xff":  "is not valid UTF-8",
		"a\x00b": "contains a control character",
		" a":     "has leading or trailing whitespace",
		"a  b":   "contains consecutive whitespace",
		"출금 가능":  "",
	} {
		if got := nameFormProblem(in); got != want {
			t.Errorf("nameFormProblem(%q) = %q, want %q", in, got, want)
		}
	}
}
