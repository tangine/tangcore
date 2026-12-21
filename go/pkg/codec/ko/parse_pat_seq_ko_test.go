//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParsePatSeqKo — elements and groups (with an optional ?/*/+ suffix word) up to ')' or '|'; an unclosed group panics
package ko

import (
	"strings"
	"testing"
)

func TestParsePatSeqKo(t *testing.T) {
	cases := []struct {
		pat  string
		ops  string
		stop int
	}{
		{"N 이다", "kw", 2},
		{"N | W", "k", 1},
		{"N ) W", "k", 1},
		{"( N ) ? ( W ) * ( D ) + ( , ) N", "?*sak", 16},
		{"( N ) 이다", "aw", 4},
		{"( N ) ?? 이다", "a?w", 5},
		{"( N )", "a", 3},
	}
	for _, c := range cases {
		p, j := parsePatSeqKo(strings.Fields(c.pat), 0)
		ops := ""
		for _, s := range p.Subs {
			ops += string(s.Op)
		}
		if p.Op != 's' || ops != c.ops || j != c.stop {
			t.Errorf("parsePatSeqKo(%q) = %q stop %d, want %q stop %d", c.pat, ops, j, c.ops, c.stop)
		}
	}
	for _, bad := range []string{"( N", "( N | W"} {
		if !panicsKo(func() { parsePatSeqKo(strings.Fields(bad), 0) }) {
			t.Errorf("parsePatSeqKo(%q) did not panic", bad)
		}
	}
}
