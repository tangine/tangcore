//ff:func feature=tangdown type=validator control=sequence
//ff:what TestRuleAt — ruleAt is the statement span of an ast.InlineRule
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRuleAt checks the span ruleAt builds from the statement position.
func TestRuleAt(t *testing.T) {
	if got := ruleAt(ast.InlineRule{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("ruleAt = %+v", got)
	}
}
