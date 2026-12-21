//ff:func feature=tangdown type=util control=sequence
//ff:what TestMatchPattern — a leading or inner / anchors to the root, none matches at any depth
package tgignore

import "testing"

func TestMatchPattern(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"foo"}, "foo", false, true},
		{[]string{"foo"}, "a/b/foo", true, true},
		{[]string{"/foo"}, "foo", true, true},
		{[]string{"/foo"}, "src/foo", true, false},
		{[]string{"foo/bar"}, "foo/bar", false, true},
		{[]string{"foo/bar"}, "x/foo/bar", false, false},
		{[]string{"/src/foo"}, "src/foo", true, true},
		{[]string{"x/build"}, "x/build", true, true},
		{[]string{"x/build"}, "build", true, false},
		// case sensitive
		{[]string{"*.GO"}, "a.go", false, false},
	})
}
