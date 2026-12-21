//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseLiteralKo — quoted values with particles, bare tokens, and rejected backticks, stray words, controls
package ko

import (
	"testing"
)

func TestParseLiteralKo(t *testing.T) {
	cases := []struct {
		in, want string
		bad      bool
	}{
		{`"VIP 고객" 과`, "VIP 고객", false},
		{`"a" 와 b`, "", true},
		{"VIP", "VIP", false},
		{"  650  ", "650", false},
		{"1.5 USD", "1.5 USD", false},
		{"`x` 와", "", true},
		{"650 만", "", true},
		{"a\x01b", "", true},
	}
	for _, c := range cases {
		got, err := parseLiteralKo(c.in, 1, "t.md")
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("parseLiteralKo(%q) = %q, %v; want %q, bad=%v", c.in, got, err, c.want, c.bad)
		}
	}
}
