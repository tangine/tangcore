//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchElemKo — a kind element spans one token of its kind (any for A, a bounded name chain for N); a keyword slot spans its first matching alternative
package ko

import (
	"testing"
)

func TestMatchElemKo(t *testing.T) {
	cases := []struct {
		pat, in string
		i, n    int
		ok      bool
	}{
		{"N", "`a`", 0, 1, true},
		{"N", "`a`", 1, 1, false},
		{"N", "a", 0, 1, false},
		{"N", "`a`.`b`", 0, 1, false},
		{"R", "`a`.`b`", 0, 1, true},
		{"B", "{a: 1}", 0, 1, true},
		{"A", "x", 0, 1, true},
		{"한/한_번만", "`x` 한 번만", 1, 1, true},
		{"한_번만/한", "한 번만", 0, 2, true},
		{"한_번만", "한 번", 0, 0, false},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		n, ok := matchElemKo(parsePatElemKo(c.pat), toks, c.i)
		if ok != c.ok || (ok && n != c.n) {
			t.Errorf("matchElemKo(%q, %q, %d) = %d, %v; want %d, %v", c.pat, c.in, c.i, n, ok, c.n, c.ok)
		}
	}
}
