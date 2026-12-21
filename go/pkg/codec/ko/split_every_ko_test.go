//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSplitEveryKo — interval split at 마다, else at the first comma or blank
package ko

import (
	"testing"
)

func TestSplitEveryKo(t *testing.T) {
	cases := []struct{ in, raw, rest string }{
		{" 30초마다 `X` 까지", "30초", " `X` 까지"},
		{"30s, `X`", "30s", ", `X`"},
		{"30s `X`", "30s", " `X`"},
		{"30s", "30s", ""},
	}
	for _, c := range cases {
		raw, rest := splitEveryKo(c.in)
		if raw != c.raw || rest != c.rest {
			t.Errorf("splitEveryKo(%q) = %q, %q; want %q, %q", c.in, raw, rest, c.raw, c.rest)
		}
	}
}
