//ff:func feature=tango type=parser control=sequence
//ff:what TestSupersedeAtKo — supersedeAtKo fills both names, their spans and the statement position
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestSupersedeAtKo checks every field supersedeAtKo sets.
func TestSupersedeAtKo(t *testing.T) {
	it := scan.Item{Text: "`a` 는 `b` 보다 우선한다", No: 2, Col: 1}
	s := supersedeAtKo(tokKo{Parts: []string{"a"}, Off: 0, End: 3}, tokKo{Parts: []string{"b"}, Off: 8, End: 11}, it)
	if s.Superseder != "a" || s.Superseded != "b" || s.SupersederSpan != spanKo(2, 1, 4) || s.SupersededSpan != spanKo(2, 9, 12) ||
		s.Line != 2 || s.Col != 1 || s.EndLine != 2 || s.EndCol != 1+len(it.Text) {
		t.Errorf("supersedeAtKo = %+v", s)
	}
}
