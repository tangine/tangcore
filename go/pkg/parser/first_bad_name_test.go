//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFirstBadName — finds the first ill-formed name, skipping quoted strings and stopping at an unclosed backtick
package parser

import "testing"

func TestFirstBadName(t *testing.T) {
	for _, tc := range []struct {
		in, name string
		bad      bool
	}{
		{"`a` is `` x", "", true},
		{"`a` means \"`` \\\" ``\" and ` b`", " b", true},
		{"`a` is a general rule", "", false},
		{"`a` is `open", "", false},
		{"no names", "", false},
	} {
		name, _, bad := firstBadName(tc.in)
		if bad != tc.bad || name != tc.name {
			t.Errorf("firstBadName(%q) = %q %v, want %q %v", tc.in, name, bad, tc.name, tc.bad)
		}
	}
}
