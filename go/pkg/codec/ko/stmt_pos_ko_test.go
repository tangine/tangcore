//ff:func feature=tango type=parser control=sequence
//ff:what TestStmtPosKo — stmtPosKo spans the item's text on its line
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestStmtPosKo checks the four positions stmtPosKo returns.
func TestStmtPosKo(t *testing.T) {
	l, c, el, ec := stmtPosKo(scan.Item{Text: "abc", No: 5, Col: 3})
	if l != 5 || c != 3 || el != 5 || ec != 6 {
		t.Errorf("stmtPosKo = %d %d %d %d", l, c, el, ec)
	}
}
