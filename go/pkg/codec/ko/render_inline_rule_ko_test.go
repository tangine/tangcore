//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderInlineRuleKo — renderInlineRuleKo rejects a rule without a host function (the condition rule has no surface form)
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRenderInlineRuleKo(t *testing.T) {
	if _, err := renderInlineRuleKo(ast.InlineRule{Name: "신용 충분"}); err == nil || !strings.Contains(err.Error(), "has no host function") {
		t.Fatalf("rule without host function: err = %v", err)
	}
}
