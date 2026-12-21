//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestUnclosedOpenerKo — the delimiter a statement never closes and its offset
package ko

import "testing"

func TestUnclosedOpenerKo(t *testing.T) {
	cases := []struct {
		in  string
		c   byte
		off int
	}{
		{"`a` 는 {b: 1 로", '{', 8},
		{"`a` 는 [\"x\" 을", '[', 8},
		{"`a` 는 \"x 을", '"', 8},
		{"`a 는", '`', 0},
		{"{a: 맥락[\"k\"} 로", 0, -1},
		{"맥락[\"k\" 에", 'c', 0},
		{"`a` 는 {b: 1} 로", 0, -1},
	}
	for _, c := range cases {
		if got, off := unclosedOpenerKo(c.in); got != c.c || off != c.off {
			t.Errorf("unclosedOpenerKo(%q) = %q, %d; want %q, %d", c.in, got, off, c.c, c.off)
		}
	}
}
