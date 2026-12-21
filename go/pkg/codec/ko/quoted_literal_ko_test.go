//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestQuotedLiteralKo — outer double quotes split from the trailing suffix
package ko

import (
	"testing"
)

func TestQuotedLiteralKo(t *testing.T) {
	cases := []struct {
		in, value, suffix string
		ok                bool
	}{
		{`"VIP 고객" 과`, "VIP 고객", " 과", true},
		{`""`, "", "", true},
		{`"열림`, "", "", false},
		{"VIP", "", "", false},
	}
	for _, c := range cases {
		v, s, ok := quotedLiteralKo(c.in)
		if v != c.value || s != c.suffix || ok != c.ok {
			t.Errorf("quotedLiteralKo(%q) = %q, %q, %v; want %q, %q, %v", c.in, v, s, ok, c.value, c.suffix, c.ok)
		}
	}
}
