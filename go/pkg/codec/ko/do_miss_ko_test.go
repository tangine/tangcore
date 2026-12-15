//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDoMissKo — the retired '해서 맥락[…]' output form is TGP-020; any other miss is TGP-014
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDoMissKo(t *testing.T) {
	cases := map[string]string{
		"`F` 해서 맥락[\"k\"] 에 `x` 를 쓴다": diag.CodeRemovedForm,
		"`F` 해서 {a: 맥락[\"k\"]} 쓴다":    diag.CodeArgBlock,
		"`F` 해서":                      diag.CodeArgBlock,
		"`해서` 맥락[\"k\"]":              diag.CodeSyntax,
		"`F` 를 한다":                    diag.CodeSyntax,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if err := doMissKo(toks, 1, "t.md"); codeOfKo(err) != want {
			t.Errorf("doMissKo(%q) = %v, want %s", in, err, want)
		}
	}
}
