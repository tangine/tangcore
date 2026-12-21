//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestWordAtKo — out-of-range indexes and non-word tokens give ""
package ko

import "testing"

// TestWordAtKo covers every branch of wordAtKo.
func TestWordAtKo(t *testing.T) {
	toks := []tokKo{{Kind: tkWordKo, Text: "는"}, {Kind: tkNameKo, Text: "`a`"}}
	for i, want := range map[int]string{-1: "", 0: "는", 1: "", 2: ""} {
		if got := wordAtKo(toks, i); got != want {
			t.Errorf("wordAtKo(%d) = %q, want %q", i, got, want)
		}
	}
}
