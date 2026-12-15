//ff:func feature=tango type=parser control=sequence
//ff:what TestDefinitionAnchorsKoTrailing — a file definition followed by extra words is a trailing-text error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestDefinitionAnchorsKoTrailing makes trailOrMissKo retry defItemKo on the
// cut line, which parses, so the error is TGP trailing text.
func TestDefinitionAnchorsKoTrailing(t *testing.T) {
	a := &ast.Document{}
	_, err := definitionAnchorsKo(a, []scan.Item{{Text: "`x` 는 `l` 을 \"a.json\" 파일에서 읽는다 덧붙임", No: 1}}, "t.md")
	if codeOfKo(err) != diag.CodeTrailingText || len(a.Defs) != 0 {
		t.Errorf("err = %v, defs %+v; want %s and no definition", err, a.Defs, diag.CodeTrailingText)
	}
}
