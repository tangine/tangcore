//ff:func feature=tangdown type=util control=sequence
//ff:what TestRulesIgnored_Negation — with ! the last matching pattern wins
package tgignore

import "testing"

func TestRulesIgnored_Negation(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"*.log", "!keep.log"}, "keep.log", false, false},
		{[]string{"*.log", "!keep.log"}, "drop.log", false, true},
		// order matters: a later pattern overrides an earlier negation
		{[]string{"!keep.log", "*.log"}, "keep.log", false, true},
		{[]string{"*.go", "!*.go"}, "a.go", false, false},
		{[]string{"*.go", "!*.go", "a.go"}, "a.go", false, true},
		// a negation on its own excludes nothing
		{[]string{"!a.go"}, "a.go", false, false},
		// "!" applies to directories as well
		{[]string{"*", "!*/"}, "src", true, false},
		{[]string{"*", "!*/"}, "src/a.go", false, true},
	})
}
