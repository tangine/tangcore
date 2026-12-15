//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDefTailMissKo — after 뜻한다: a whole type tail then more is TGP-015, a broken type tail TGP-014, anything else TGP-015
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefTailMissKo(t *testing.T) {
	cases := map[string]string{
		", 타입 `T` 덤": diag.CodeTrailingText,
		", 타입":       diag.CodeSyntax,
		"타입 Text":    diag.CodeSyntax,
		"덤 더":        diag.CodeTrailingText,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if err := defTailMissKo(toks, scan.Item{No: 1}, "t.md"); codeOfKo(err) != want {
			t.Errorf("defTailMissKo(%q) = %v, want %s", in, err, want)
		}
	}
}
