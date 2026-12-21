//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseMissingSubject — a document without tangdown:Subject is a parser error
package parser

import "testing"

// TestParseMissingSubject verifies that a document with tangdown:Cases but no
// tangdown:Subject section is rejected (Subject is required by the parser, not
// deferred to the validator).
func TestParseMissingSubject(t *testing.T) {
	src := "## tangdown:Cases\n- in case of `x`\n  - `a` is required\n"
	_, err := ParseSource(src, "missing_subject.md")
	if err == nil {
		t.Fatal("expected error for missing tangdown:Subject, got nil")
	}
}
