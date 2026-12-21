//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateCheckingCycle — mutually "checking" cases form a forbidden cycle
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateCheckingCycle verifies that case `x` checking `y` while `y`
// checks `x` back is rejected as a checking cycle.
func TestValidateCheckingCycle(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `x`\n" +
		"  1. `a` is a general rule checking `y`\n\n" +
		"- in case of `y`\n" +
		"  1. `b` is a general rule checking `x`\n"
	doc, err := parser.ParseSource(src, "checking_cycle.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	err = Validate(doc)
	if err == nil {
		t.Fatal("expected checking cycle violation, got nil")
	}
	if !strings.Contains(err.Error(), "checking cycle") {
		t.Errorf("error = %v, want mention of 'checking cycle'", err)
	}
}
