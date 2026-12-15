//ff:func feature=tango type=validator control=sequence
//ff:what TestRuleCallAliases — the uses alias; unqualified and function-less rules give none
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRuleCallAliases(t *testing.T) {
	if got := ruleCallAliases(ast.InlineRule{Using: &ast.Ref{Alias: "u", Name: "F"}}); !reflect.DeepEqual(got, []string{"u"}) {
		t.Fatalf("got %v", got)
	}
	if got := ruleCallAliases(ast.InlineRule{Using: &ast.Ref{Name: "F"}}); got != nil {
		t.Fatalf("unqualified: %v", got)
	}
	if got := ruleCallAliases(ast.InlineRule{}); got != nil {
		t.Fatalf("no host function: %v", got)
	}
}
