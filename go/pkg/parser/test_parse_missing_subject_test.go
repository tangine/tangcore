//ff:func feature=tango type=parser control=sequence
//ff:what TestParseMissingSubject — a document without tango:Subject is a parser error
package parser

import "testing"

// TestParseMissingSubject verifies that a document with tango:Cases but no
// tango:Subject section is rejected (Subject is required by the parser, not
// deferred to the validator).
func TestParseMissingSubject(t *testing.T) {
	src := "## tango:Cases\n- in case of `x`\n  - `a` is required\n"
	_, err := ParseSource(src, "missing_subject.md")
	if err == nil {
		t.Fatal("expected error for missing tango:Subject, got nil")
	}
}
