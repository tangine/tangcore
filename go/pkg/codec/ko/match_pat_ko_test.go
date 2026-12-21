//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchPatKo — sequence, alternatives, optional, greedy repetition (an empty repeat stops), and captured or bare elements
package ko

import (
	"testing"
)

func TestMatchPatKo(t *testing.T) {
	cases := []struct {
		pat, in string
		ok      bool
		caps    int
	}{
		{"N:a 은/는? 참조한다", "`p` 는 참조한다", true, 1},
		{"N:a 은/는? 참조한다", "`p` 참조한다", true, 1},
		{"N:a (> N:a)* 이다", "`a` > `b` > `c` 이다", true, 3},
		{"N:a (> N:a)* 이다", "`a` 이다", true, 1},
		{"(면 | 이면:m) 이다", "이면 이다", true, 1},
		{"( W? ) * 끝", "", false, 0},
		{"N:a 이다", "`a` 가", false, 0},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		got := -1
		end := func(j int, cs []capKo) bool {
			got = len(cs)
			return j == len(toks)
		}
		if ok := matchPatKo(compilePatternKo(c.pat), toks, 0, nil, end); ok != c.ok || (ok && got != c.caps) {
			t.Errorf("matchPatKo(%q, %q) = %v with %d caps, want %v with %d", c.pat, c.in, ok, got, c.ok, c.caps)
		}
	}
}
