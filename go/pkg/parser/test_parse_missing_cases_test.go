//ff:func feature=tango type=parser control=sequence
//ff:what TestParseMissingCases — a document with tango:Subject but no tango:Cases is a parser error
package parser

import "testing"

// TestParseMissingCases verifies that a document with a tango:Subject
// section but no tango:Cases section is rejected (Cases is required by the
// parser, not deferred to the validator).
func TestParseMissingCases(t *testing.T) {
	src := "## tango:Subject\n- this document is `t` of `p`\n"
	_, err := ParseSource(src, "missing_cases.md")
	if err == nil {
		t.Fatal("expected error for missing tango:Cases, got nil")
	}
}
