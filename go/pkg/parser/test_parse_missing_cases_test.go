//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseMissingCases — a document with tangdown:Subject but no tangdown:Cases is a parser error
package parser

import "testing"

// TestParseMissingCases verifies that a document with a tangdown:Subject
// section but no tangdown:Cases section is rejected (Cases is required by the
// parser, not deferred to the validator).
func TestParseMissingCases(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n"
	_, err := ParseSource(src, "missing_cases.md")
	if err == nil {
		t.Fatal("expected error for missing tangdown:Cases, got nil")
	}
}
