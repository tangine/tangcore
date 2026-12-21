//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestMatchAltKo — the first alternative that matches wins; none matching is false
package ko

import (
	"testing"
)

func TestMatchAltKo(t *testing.T) {
	alts := []*patKo{parsePatElemKo("면"), parsePatElemKo("이면")}
	done := func(j int, _ []capKo) bool { return true }
	cases := map[string]bool{"이면": true, "면": true, "가": false}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := matchAltKo(alts, toks, 0, nil, done); got != want {
			t.Errorf("matchAltKo(%q) = %v, want %v", in, got, want)
		}
	}
}
