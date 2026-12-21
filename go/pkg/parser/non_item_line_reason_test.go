//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNonItemLineReason — each kind of unreadable section line gets its own reason
package parser

import "testing"

func TestNonItemLineReason(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"* a", "unsupported list marker (use \"- \" or \"N. \" followed by a space)"},
		{"#2 note", "not a heading ('#' must be followed by a space) and not a list item"},
		{"```go", "fenced code block inside a tangdown section (move it outside the section)"},
		{"prose", "not a list item (text inside a tangdown section must be \"- \" or \"N. \" items)"},
	} {
		if got := nonItemLineReason(tc.in); got != tc.want {
			t.Errorf("nonItemLineReason(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
