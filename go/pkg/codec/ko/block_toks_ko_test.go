//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestBlockToksKo — in a statement that takes blocks an unclosed {…} is TGP-019, any other unclosed delimiter TGP-014
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestBlockToksKo(t *testing.T) {
	if toks, err := blockToksKo(scan.Item{Text: "{a: 1} 로 `F` 한다", No: 1}, "t.md"); err != nil || len(toks) != 4 {
		t.Errorf("closed: got %v, %v; want 4 tokens", toks, err)
	}
	cases := map[string]string{
		"{a: 1 로 `F` 한다": diag.CodeArgBlock,
		"`F 한다":          diag.CodeSyntax,
	}
	for in, want := range cases {
		if _, err := blockToksKo(scan.Item{Text: in, No: 1}, "t.md"); codeOfKo(err) != want {
			t.Errorf("blockToksKo(%q) = %v, want %s", in, err, want)
		}
	}
}
