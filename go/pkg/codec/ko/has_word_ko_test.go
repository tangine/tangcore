//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestHasWordKo — only a bare word counts; the same text in a name or a string does not
package ko

import (
	"testing"
)

func TestHasWordKo(t *testing.T) {
	cases := map[string]bool{
		"`f` 는 필수다":       true,
		"`필수다` 는 \"필수다\"": false,
		"`f` 는 필수":        false,
		"":                false,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := hasWordKo(toks, "필수다"); got != want {
			t.Errorf("hasWordKo(%q) = %v, want %v", in, got, want)
		}
	}
}
