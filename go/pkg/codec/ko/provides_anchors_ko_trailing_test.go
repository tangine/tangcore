//ff:func feature=tango type=parser control=sequence
//ff:what TestProvidesAnchorsKoTrailing — an endpoint head followed by extra words is a trailing-text error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestProvidesAnchorsKoTrailing makes trailOrMissKo retry endpointHeadKo on
// the cut line, which parses, so the error is TGP trailing text.
func TestProvidesAnchorsKoTrailing(t *testing.T) {
	a := &ast.Document{}
	_, err := providesAnchorsKo(a, []scan.Item{{Text: "`결제` 를 한다면 덧붙임", No: 1}}, "t.md")
	if codeOfKo(err) != diag.CodeTrailingText || len(a.Provides) != 0 {
		t.Errorf("err = %v, provides %+v; want %s", err, a.Provides, diag.CodeTrailingText)
	}
}
