//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestQuoteEndKo — a "…" string honours backslash escapes, a backtick name does not; unclosed is -1
package ko

import (
	"testing"
)

func TestQuoteEndKo(t *testing.T) {
	cases := map[string]int{
		"\"a\\\"b\" 와": 6,
		"`a\\` 는":      4,
		"\"a":          -1,
		"`a":           -1,
	}
	for in, want := range cases {
		if got := quoteEndKo(in); got != want {
			t.Errorf("quoteEndKo(%q) = %d, want %d", in, got, want)
		}
	}
}
