//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchWordsKo — the bare words must all fit and appear in order; a name or another word breaks the match
package ko

import (
	"testing"
)

func TestMatchWordsKo(t *testing.T) {
	cases := []struct {
		in string
		i  int
		ok bool
	}{
		{"`F` 한 번만", 1, true},
		{"한 번만", 1, false},
		{"한 `번만`", 0, false},
		{"한 번", 0, false},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		if got := matchWordsKo([]string{"한", "번만"}, toks, c.i); got != c.ok {
			t.Errorf("matchWordsKo(%q, %d) = %v, want %v", c.in, c.i, got, c.ok)
		}
	}
}
