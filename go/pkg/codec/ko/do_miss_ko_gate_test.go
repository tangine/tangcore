//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestDoMissKoGate — a 확신 gate after a negated condition and a non-integer certainty percent are coded errors
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// TestDoMissKoGate covers doMissKo's gate-place and certainty-number errors.
func TestDoMissKoGate(t *testing.T) {
	cases := map[string]string{
		"`C` 가 아니면 확신 75% 이상이면 `F` 한다": diag.CodeGatePlace,
		"`C` 확신 7.5 % 이상이면 `F` 한다":     diag.CodeNumber,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if err := doMissKo(toks, 1, "t.md"); codeOfKo(err) != want {
			t.Errorf("doMissKo(%q) = %v, want %s", in, err, want)
		}
	}
}
