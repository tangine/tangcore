//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsLevelClause — ", level fail|review" and nothing after it is a level clause
package parser

import "testing"

func TestIsLevelClause(t *testing.T) {
	cases := map[string]bool{
		", level fail":       true,
		"  , level review":   true,
		", level fail extra": false,
		", level maybe":      false,
		"level fail":         false,
	}
	for in, want := range cases {
		if got := isLevelClause(in); got != want {
			t.Errorf("isLevelClause(%q) = %v, want %v", in, got, want)
		}
	}
}
