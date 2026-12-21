//ff:func feature=tangdown type=util control=sequence
//ff:what TestHandleControlCaseBegin — CASE-BEGIN of an already-declared case reopens it
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestHandleControlCaseBegin: a CASE-BEGIN naming a case node already read
// (a case resumed after prose) sets curCase back to that case.
func TestHandleControlCaseBegin(t *testing.T) {
	d := newDec(testWire)
	d.caseByTID[9] = 2
	pending := -1
	rp := hcControlRaw(t, tangine.ControlPacket{Code: tangine.ControlCaseBegin, Arg: 9})
	if err := handleControl(d, &pending, rp); err != nil {
		t.Fatalf("handleControl: %v", err)
	}
	if d.curCase != 2 {
		t.Errorf("curCase = %d, want 2", d.curCase)
	}
}
