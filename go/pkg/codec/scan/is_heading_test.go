//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsHeading — tests isHeading for heading prefixes, leading whitespace, and non-heading text
package scan

import "testing"

func TestIsHeading(t *testing.T) {
	if !isHeading("# Title") {
		t.Errorf("isHeading(%q) = false, want true", "# Title")
	}
	if !isHeading("## tangdown:Subject") {
		t.Errorf("isHeading(%q) = false, want true", "## tangdown:Subject")
	}
	// Leading whitespace is trimmed before the prefix check.
	if !isHeading("  # indented") {
		t.Errorf("isHeading(%q) = false, want true", "  # indented")
	}
	if isHeading("prose line") {
		t.Errorf("isHeading(%q) = true, want false", "prose line")
	}
	if isHeading("") {
		t.Errorf("isHeading(%q) = true, want false", "")
	}
	if isHeading("  ") {
		t.Errorf("isHeading(%q) = true, want false", "  ")
	}
	for _, s := range []string{"#tag", "#2 note", "####### seven", "-#", "    # four spaces"} {
		if isHeading(s) {
			t.Errorf("isHeading(%q) = true, want false (not an ATX heading)", s)
		}
	}
	for _, s := range []string{"#", "###", "###### six", "##\ttab"} {
		if !isHeading(s) {
			t.Errorf("isHeading(%q) = false, want true", s)
		}
	}
}
