//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsCheckingClause — "checking `case`" opens a checking clause; the keyword alone or another word does not
package parser

import "testing"

func TestIsCheckingClause(t *testing.T) {
	cases := map[string]bool{
		"checking `C`":        true,
		" checking `a`.`C` x": true,
		"checking":            false,
		"checking nothing":    false,
		"uses `f`.`R`":        false,
	}
	for in, want := range cases {
		if got := isCheckingClause(in); got != want {
			t.Errorf("isCheckingClause(%q) = %v, want %v", in, got, want)
		}
	}
}
