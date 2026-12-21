//ff:func feature=tangdown type=util control=sequence
//ff:what TestRulesIgnored_DirPattern — a trailing / matches directories only, component by component (suffix bug regression)
package tgignore

import "testing"

func TestRulesIgnored_DirPattern(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"vendor/"}, "vendor", true, true},
		{[]string{"vendor/"}, "vendor", false, false},
		{[]string{"vendor/"}, "a/b/vendor", true, true},
		// regression: "foo/" used to match "barfoo" through a suffix check
		{[]string{"foo/"}, "barfoo", true, false},
		{[]string{"foo/"}, "src/barfoo", true, false},
		{[]string{"foo/"}, "foo", true, true},
		{[]string{"bar/foo/"}, "x/bar/foo", true, false},
		{[]string{"bar/foo/"}, "bar/foo", true, true},
		{[]string{"bar/foo/"}, "bar/foo", false, false},
	})
}
