//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseUnknownSection — an unrecognized tangdown: section name is a parser error
package parser

import "testing"

// TestParseUnknownSection verifies that a `## tangdown:Bogus` heading (not one
// of the seven recognized sections) is rejected.
func TestParseUnknownSection(t *testing.T) {
	src := "## tangdown:Bogus\n- something\n"
	_, err := ParseSource(src, "unknown_section.md")
	if err == nil {
		t.Fatal("expected error for unknown tangdown section, got nil")
	}
}
