//ff:func feature=tango type=parser control=sequence
//ff:what TestInternalAnchorsKoIntervalCut — an interval head with extra words is not cut back to the interval; the original error stands
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestInternalAnchorsKoIntervalCut gives "매 30초마다 덧붙임": every cut
// starting with 매 and not ending in 까지 keeps the head's error, so no
// trailing-text error is reported.
func TestInternalAnchorsKoIntervalCut(t *testing.T) {
	a := &ast.Document{}
	_, err := internalAnchorsKo(a, []scan.Item{{Text: "매 30초마다 덧붙임", No: 1}}, "t.md")
	if err == nil || codeOfKo(err) == diag.CodeTrailingText || len(a.Internals) != 0 {
		t.Errorf("err = %v (%s), internals %+v; want a head error, not trailing text", err, codeOfKo(err), a.Internals)
	}
}
