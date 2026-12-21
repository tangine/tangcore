//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestLiteralNeedsQuoteKo — literals that would not survive an unquoted round trip
package ko

import (
	"testing"
)

func TestLiteralNeedsQuoteKo(t *testing.T) {
	cases := map[string]bool{
		"": true, "VIP 고객": true, "a,b": true, "a`b": true, "a\x01": true,
		`"x`: true, "[a": true, "을": true, "다음": true, "다음을": true, "기준": true,
		"마을을": true, "VIP와": true, "VIP": false, "650": false, "사과": false, "마을": false,
	}
	for in, want := range cases {
		if got := literalNeedsQuoteKo(in); got != want {
			t.Errorf("literalNeedsQuoteKo(%q) = %v, want %v", in, got, want)
		}
	}
}
