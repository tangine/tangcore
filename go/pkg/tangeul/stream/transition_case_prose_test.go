//ff:func feature=tangdown type=util control=sequence
//ff:what TestTransitionCaseProse — a ProseBlock inside an open case emits nothing and keeps it open
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestTransitionCaseProse: blank lines and other prose between statements of a
// case must not close the case (B2).
func TestTransitionCaseProse(t *testing.T) {
	st := &caseState{open: true, idx: 0, tid: 100}
	out := transitionCase(testEnc(transitionCaseTT()), st, doc.Block{Kind: doc.ProseBlock})
	if len(out) != 0 {
		t.Errorf("out = %v, want empty", out)
	}
	if !st.open || st.idx != 0 || st.tid != 100 {
		t.Errorf("st = %+v, want unchanged open idx=0 tid=100", st)
	}
}
