//ff:func feature=tangdown type=parser control=sequence
//ff:what TestMalformedHeaderErrors — every malformed header line is reported in order; valid headers are not
package parser

import "testing"

func TestMalformedHeaderErrors(t *testing.T) {
	lines := []string{"## tangdown:Subject", "##tangdown:Rules", "text", "### tangdown:Cases"}
	errs := malformedHeaderErrors(lines, "f.md")
	if len(errs) != 2 || errorLine(errs[0]) != 2 || errorLine(errs[1]) != 4 {
		t.Fatalf("expected errors at lines 2 and 4, got %v", errs)
	}
	if errs := malformedHeaderErrors([]string{"## tangdown:Subject"}, "f.md"); len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}
