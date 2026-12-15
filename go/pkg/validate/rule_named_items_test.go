//ff:func feature=tango type=util control=sequence
//ff:what TestRuleNamedItems — rule name, uses ref, with terms and grounds
package validate

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRuleNamedItems(t *testing.T) {
	got := ruleNamedItems([]ast.InlineRule{{Name: "r", Line: 1, Using: &ast.Ref{Name: "f"}, With: []string{"w"}, Grounds: []string{"g"}}})
	want := []namedItem{{"Rules entry", "r", ast.Span{Line: 1}}, {"function reference", "f", ast.Span{Line: 1}}, {"with term", "w", ast.Span{Line: 1}}, {"grounds name", "g", ast.Span{Line: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
