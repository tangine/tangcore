//ff:func feature=tango type=parser control=sequence
//ff:what TestCheckRequiredSections — missing Subject, none of Cases/Provides/Internal, empty Cases, case-less Provides/Internal, and the success path
package parser

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckRequiredSections(t *testing.T) {
	subj := section{Name: "Subject", HeaderLine: 1}
	cases := section{Name: "Cases", HeaderLine: 4}
	provides := section{Name: "Provides", HeaderLine: 7}
	internal := section{Name: "Internal", HeaderLine: 9}
	full := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	empty := &ast.Document{}
	if err := checkRequiredSections(full, []section{subj, cases}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := checkRequiredSections(empty, []section{subj, provides}, "f.md"); err != nil {
		t.Fatalf("Provides without Cases: unexpected error: %v", err)
	}
	if err := checkRequiredSections(empty, []section{subj, internal}, "f.md"); err != nil {
		t.Fatalf("Internal without Cases: unexpected error: %v", err)
	}
	if err := checkRequiredSections(full, []section{cases}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:1: tango:Subject section is required") {
		t.Fatalf("expected missing Subject, got %v", err)
	}
	if err := checkRequiredSections(full, []section{subj}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:1: at least one of tango:Cases, tango:Provides, tango:Internal sections is required") {
		t.Fatalf("expected none of Cases/Provides/Internal, got %v", err)
	}
	if err := checkRequiredSections(empty, []section{subj, cases, provides}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:4: tango:Cases requires at least one") {
		t.Fatalf("expected empty Cases at line 4, got %v", err)
	}
}
