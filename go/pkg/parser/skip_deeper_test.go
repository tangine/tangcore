//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSkipDeeper — skips only entries indented deeper than the base
package parser

import "testing"

func TestSkipDeeper(t *testing.T) {
	entries := []lineEntry{{Indent: 2}, {Indent: 4}, {Indent: 4}, {Indent: 2}}
	if got := skipDeeper(entries, 1, 2); got != 3 {
		t.Fatalf("expected 3, got %d", got)
	}
	if got := skipDeeper(entries, 1, 0); got != 4 {
		t.Fatalf("expected 4 (end), got %d", got)
	}
}
