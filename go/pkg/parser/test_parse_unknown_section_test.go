//ff:func feature=tango type=parser control=sequence
//ff:what TestParseUnknownSection — an unrecognized tango: section name is a parser error
package parser

import "testing"

// TestParseUnknownSection verifies that a `## tango:Bogus` heading (not one
// of the seven recognized sections) is rejected.
func TestParseUnknownSection(t *testing.T) {
	src := "## tango:Bogus\n- something\n"
	_, err := ParseSource(src, "unknown_section.md")
	if err == nil {
		t.Fatal("expected error for unknown tango section, got nil")
	}
}
