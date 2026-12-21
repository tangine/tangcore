//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseCertainty — "if at least N% certain" gate, not used by the spec's three examples
package parser

import "testing"

// TestParseCertainty exercises a provides-body do statement's certainty clause.
func TestParseCertainty(t *testing.T) {
	src := "" +
		"## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `x`\n" +
		"  1. `a` is a general rule\n\n" +
		"## tangdown:Provides\n" +
		"- provides `p`\n" +
		"  1. do `arm`.`placeCup` once when `x` if at least 75% certain\n"
	doc, err := ParseSource(src, "certainty.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	execs := doc.Provides[0].Execs
	if len(execs) != 1 {
		t.Fatalf("Execs = %+v, want 1", execs)
	}
	cert := execs[0].Certainty
	if cert == nil || cert.Op != "at least" || cert.Percent != 75 {
		t.Errorf("Certainty = %+v, want {at least 75}", cert)
	}
}
