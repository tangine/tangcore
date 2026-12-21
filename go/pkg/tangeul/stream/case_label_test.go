//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseLabel — case name with a document, index fallback without one or out of range
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestCaseLabel covers the named case and the "#index" fallbacks.
func TestCaseLabel(t *testing.T) {
	e := testEnc(nil)
	if got := caseLabel(e, 0); got != "#0" {
		t.Errorf("no document: got %q, want #0", got)
	}
	e.ast = &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	if got := caseLabel(e, 0); got != "c" {
		t.Errorf("in range: got %q, want c", got)
	}
	if got := caseLabel(e, 1); got != "#1" {
		t.Errorf("out of range: got %q, want #1", got)
	}
	if got := caseLabel(e, -1); got != "#-1" {
		t.Errorf("negative: got %q, want #-1", got)
	}
}
