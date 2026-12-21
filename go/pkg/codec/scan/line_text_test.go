//ff:func feature=tangdown type=parser control=sequence
//ff:what TestLineText — tests lineText drops a BOM only on line 1
package scan

import "testing"

func TestLineText(t *testing.T) {
	src := []byte("\ufeffab")
	if got := lineText(src, 0, len(src), 1); got != "ab" {
		t.Errorf("line 1 = %q, want BOM dropped", got)
	}
	if got := lineText(src, 0, len(src), 2); got != "\ufeffab" {
		t.Errorf("line 2 = %q, want verbatim", got)
	}
}
