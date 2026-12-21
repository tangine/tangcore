//ff:func feature=tangdown type=parser control=sequence
//ff:what TestTakeDoCondKeyword — 'when' and 'unless' are consumed with their negation flag; anything else is an error
package parser

import (
	"strings"
	"testing"
)

func TestTakeDoCondKeyword(t *testing.T) {
	rest, unless, err := takeDoCondKeyword("when `a`", 1, "f.md")
	if err != nil || unless || strings.TrimSpace(rest) != "`a`" {
		t.Fatalf("when: got %q %v %v", rest, unless, err)
	}
	rest, unless, err = takeDoCondKeyword("unless `a`", 2, "f.md")
	if err != nil || !unless || strings.TrimSpace(rest) != "`a`" {
		t.Fatalf("unless: got %q %v %v", rest, unless, err)
	}
	rest, unless, err = takeDoCondKeyword("whenever `a`", 3, "f.md")
	if err == nil || !strings.Contains(err.Error(), "f.md:3: expected 'when' or 'unless' in do edge") {
		t.Fatalf("expected the keyword error, got %v", err)
	}
	if unless || rest != "whenever `a`" {
		t.Errorf("error path must return the input unchanged and unless=false, got %q %v", rest, unless)
	}
}
