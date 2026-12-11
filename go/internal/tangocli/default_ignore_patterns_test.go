//ff:func feature=cli type=command control=sequence
//ff:what TestDefaultIgnorePatterns — no directory is left out by default
package tangocli

import "testing"

// TestDefaultIgnorePatterns checks that defaultIgnorePatterns holds no pattern.
func TestDefaultIgnorePatterns(t *testing.T) {
	if got := defaultIgnorePatterns(); len(got) != 0 {
		t.Errorf("defaultIgnorePatterns() = %q, want none", got)
	}
}
