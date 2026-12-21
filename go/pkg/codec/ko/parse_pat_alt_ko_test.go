//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParsePatAltKo — '|'-separated sequences compile into one alternatives node, stopping at ')' or the end
package ko

import (
	"strings"
	"testing"
)

func TestParsePatAltKo(t *testing.T) {
	cases := []struct {
		pat        string
		alts, stop int
	}{
		{"N", 1, 1},
		{"면 | 이면 N | W", 3, 6},
		{"면 | 이면 ) N", 2, 3},
	}
	for _, c := range cases {
		p, j := parsePatAltKo(strings.Fields(c.pat), 0)
		if p.Op != 'a' || len(p.Subs) != c.alts || j != c.stop {
			t.Errorf("parsePatAltKo(%q) = %c with %d alts, stop %d; want %d alts, stop %d", c.pat, p.Op, len(p.Subs), j, c.alts, c.stop)
		}
	}
}
