//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderRule — renderRule rejects a rule without a host function
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderRule checks that a rule with no host function (the removed
// expression rule) has no surface form and is an error.
func TestRenderRule(t *testing.T) {
	if got, err := renderRule(ast.InlineRule{Name: "r"}); err == nil || got != "" {
		t.Errorf("rule without host function: got %q, err %v", got, err)
	}
}
