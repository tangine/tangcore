//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchIgnoreSegments — segments match parts one to one, a nil segment hands over to matchDoubleStar
package tgignore

import (
	"regexp"
	"testing"
)

// TestMatchIgnoreSegments covers every branch of matchIgnoreSegments.
func TestMatchIgnoreSegments(t *testing.T) {
	a := regexp.MustCompile("^a$")
	cases := []struct {
		parts []string
		segs  []*regexp.Regexp
		want  bool
	}{
		{nil, nil, true},
		{[]string{"a"}, nil, false},
		{[]string{"a", "b"}, []*regexp.Regexp{a, nil}, true},
		{nil, []*regexp.Regexp{a}, false},
		{[]string{"b"}, []*regexp.Regexp{a}, false},
		{[]string{"a"}, []*regexp.Regexp{a}, true},
	}
	for _, c := range cases {
		if got := matchIgnoreSegments(c.parts, c.segs); got != c.want {
			t.Errorf("matchIgnoreSegments(%q, %d segs) = %v, want %v", c.parts, len(c.segs), got, c.want)
		}
	}
}
