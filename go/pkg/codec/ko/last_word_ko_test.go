//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestLastWordKo — the last token's text when it is a bare word, else ""
package ko

import (
	"testing"
)

func TestLastWordKo(t *testing.T) {
	cases := map[string]string{
		"`X` 는 일반 규칙이다": "규칙이다",
		"`F` 를 `G`":     "",
		"":              "",
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := lastWordKo(toks); got != want {
			t.Errorf("lastWordKo(%q) = %q, want %q", in, got, want)
		}
	}
}
