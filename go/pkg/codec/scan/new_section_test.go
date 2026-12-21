//ff:func feature=tangdown type=parser control=sequence
//ff:what TestNewSection — tests newSection's name, header number, content lines, and resume index
package scan

import "testing"

func TestNewSection(t *testing.T) {
	lines := ScanLines([]byte("x\n## tangdown:A\n- a\n## B\n"))
	sec, next := newSection(lines, make([]bool, len(lines)), 1, "A")
	if sec.Name != "A" || sec.HeaderNo != 2 || len(sec.Lines) != 1 || next != 3 {
		t.Errorf("newSection = %+v next=%d", sec, next)
	}
	if sec.HeaderSpan != lines[1].Span {
		t.Errorf("HeaderSpan = %+v, want %+v", sec.HeaderSpan, lines[1].Span)
	}
}
