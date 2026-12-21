//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIndexOutsideQuotesKo — keyword search skips backtick names and escaped JSON strings
package ko

import (
	"testing"
)

func TestIndexOutsideQuotesKo(t *testing.T) {
	cases := []struct {
		s, kw string
		want  int
	}{
		{"a 뜻한다", "뜻한다", 2},
		{"\"뜻한다\" 을 뜻한다", "뜻한다", 16},
		{"\"a\\\"뜻한다\" 뜻한다", "뜻한다", 15},
		{"`마다` 까지", "마다", -1},
		{"`x` 30초마다", "마다", 9},
		{"\"unterminated", "x", -1},
	}
	for _, c := range cases {
		if got := indexOutsideQuotesKo(c.s, c.kw); got != c.want {
			t.Errorf("indexOutsideQuotesKo(%q, %q) = %d, want %d", c.s, c.kw, got, c.want)
		}
	}
}
