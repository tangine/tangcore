//ff:func feature=tango type=parser control=sequence
//ff:what TestMatchSupersedeKo — '`X` 면 `Y` 배제한다' is an edge X over Y; another particle is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchSupersedeKo(t *testing.T) {
	toks, _ := tokenizeKo("`X` 이면 `Y` 배제한다")
	if s, err := matchSupersedeKo(toks, scan.Item{No: 4}, "t.md"); err != nil || s.Superseder != "X" || s.Superseded != "Y" || s.Line != 4 {
		t.Errorf("matchSupersedeKo(edge) = %+v, %v; want X over Y at line 4", s, err)
	}
	toks, _ = tokenizeKo("`X` 와 `Y` 배제한다")
	if _, err := matchSupersedeKo(toks, scan.Item{No: 4}, "t.md"); codeOfKo(err) != diag.CodeSyntax {
		t.Errorf("matchSupersedeKo(와) err = %v, want %s", err, diag.CodeSyntax)
	}
}
