//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDefMissKo — a definition miss without a leading name is TGP-014, with one it is TGP-013
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefMissKo(t *testing.T) {
	cases := map[string]string{
		"":         diag.CodeSyntax,
		"이름 은 1":   diag.CodeSyntax,
		"`이름` 은 1": diag.CodeUnknownStatement,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if err := defMissKo(toks, scan.Item{Text: in, No: 1}, "t.md"); codeOfKo(err) != want {
			t.Errorf("defMissKo(%q) = %v, want %s", in, err, want)
		}
	}
}
