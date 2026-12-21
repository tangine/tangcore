//ff:func feature=tangdown type=parser control=sequence
//ff:what TestBareWords — words split at top-level blanks, names and blocks kept whole, trailing commas and empty pieces dropped
package parser

import (
	"slices"
	"testing"
)

// TestBareWords checks bareWords on text with a name, a block, a comma and
// doubled blanks, and on empty text.
func TestBareWords(t *testing.T) {
	got := bareWords("a  `b c`, {d e} f,")
	if want := []string{"a", "`b c`", "{d e}", "f"}; !slices.Equal(got, want) {
		t.Errorf("bareWords = %q, want %q", got, want)
	}
	if got := bareWords(""); got != nil {
		t.Errorf("bareWords(\"\") = %q, want nil", got)
	}
}
