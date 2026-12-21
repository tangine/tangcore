//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFirstBadNameKo — first invalid backtick name, skipping double-quoted text and stopping at an unclosed backtick
package ko

import (
	"testing"
)

func TestFirstBadNameKo(t *testing.T) {
	cases := []struct {
		in, name, reason string
		ok               bool
	}{
		{"`a` 와 `b`", "", "", false},
		{"`a` 와 `  b`", "  b", "leading or trailing whitespace in name", true},
		{"`x` 가 \"`` 안\" 이면", "", "", false},
		{"`a` 와 ``", "", "empty name", true},
		{"`열림만", "", "", false},
		{"plain", "", "", false},
	}
	for _, c := range cases {
		name, reason, ok := firstBadNameKo(c.in)
		if ok != c.ok || name != c.name || reason != c.reason {
			t.Errorf("firstBadNameKo(%q) = %q, %q, %v; want %q, %q, %v", c.in, name, reason, ok, c.name, c.reason, c.ok)
		}
	}
}
