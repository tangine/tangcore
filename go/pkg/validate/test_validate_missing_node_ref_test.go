//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateMissingNodeRef — a don't edge naming an unregistered attacker is a violation
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateMissingNodeRef verifies that `don't 'a' when 'ghost'`, where
// `ghost` is never registered as a node, is reported by Validate.
func TestValidateMissingNodeRef(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Cases\n" +
		"- in case of `x`\n" +
		"  1. `a` is a general rule\n" +
		"  2. don't `a` when `ghost`\n"
	doc, err := parser.ParseSource(src, "missing_ref.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	err = Validate(doc)
	if err == nil {
		t.Fatal("expected missing node reference violation, got nil")
	}
	if !strings.Contains(err.Error(), `"ghost"`) {
		t.Errorf("error = %v, want mention of \"ghost\"", err)
	}
}
