//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchDoubleStar — a trailing ** needs one part, otherwise ** skips parts until the rest matches
package tgignore

import (
	"regexp"
	"testing"
)

// TestMatchDoubleStar covers every branch of matchDoubleStar.
func TestMatchDoubleStar(t *testing.T) {
	b := []*regexp.Regexp{regexp.MustCompile("^b$")}
	cases := []struct {
		parts []string
		rest  []*regexp.Regexp
		want  bool
	}{
		{nil, nil, false},
		{[]string{"b"}, append(b, nil), false},
		{[]string{"b", "x"}, append(b, nil), true},
		{[]string{"b", "x", "b"}, []*regexp.Regexp{b[0], nil, nil, b[0]}, true},
		{[]string{"x"}, nil, true},
		{[]string{"b"}, b, true},
		{[]string{"x", "y", "b"}, b, true},
		{[]string{"x"}, b, false},
	}
	for _, c := range cases {
		if got := matchDoubleStar(c.parts, c.rest); got != c.want {
			t.Errorf("matchDoubleStar(%q, %d segs) = %v, want %v", c.parts, len(c.rest), got, c.want)
		}
	}
}
