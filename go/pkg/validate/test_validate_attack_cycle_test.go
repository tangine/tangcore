//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateAttackCycle — mutually attacking nodes form a forbidden defeat cycle
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateAttackCycle verifies that node `a` attacking `b` while `b`
// attacks `a` back, within the same case, is rejected as a don't-edge cycle.
func TestValidateAttackCycle(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `x`\n" +
		"  1. `a` is a general rule\n" +
		"  2. `b` is a general rule\n" +
		"  3. don't `a` when `b`\n" +
		"  4. don't `b` when `a`\n"
	doc, err := parser.ParseSource(src, "attack_cycle.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	err = Validate(doc)
	if err == nil {
		t.Fatal("expected don't-edge cycle violation, got nil")
	}
	if !strings.Contains(err.Error(), "don't cycle") {
		t.Errorf("error = %v, want mention of \"don't cycle\"", err)
	}
}
