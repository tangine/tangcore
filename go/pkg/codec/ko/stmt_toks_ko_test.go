//ff:func feature=tango type=parser control=sequence
//ff:what TestStmtToksKo — an item tokenizes into delimiter units; an unclosed delimiter is TGP-014 at the item's line
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestStmtToksKo(t *testing.T) {
	if toks, err := stmtToksKo(scan.Item{Text: "`f` 는 필수다", No: 2}, "t.md"); err != nil || len(toks) != 3 {
		t.Errorf("stmtToksKo(ok) = %d tokens, %v; want 3, nil", len(toks), err)
	}
	if toks, err := stmtToksKo(scan.Item{Text: "{a: 1", No: 2}, "t.md"); toks != nil || codeOfKo(err) != diag.CodeSyntax {
		t.Errorf("stmtToksKo(unclosed) = %v, %v; want nil, %s", toks, err, diag.CodeSyntax)
	}
}
