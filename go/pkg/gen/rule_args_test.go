//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestRuleArgs — a node's own args; with a same-named Rules entry its args follow, the node's value winning on a shared name
package gen

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRuleArgs(t *testing.T) {
	own := []ast.DoArg{{Name: "a", Kind: ast.StringArg, Value: "node"}}
	gc := &genContext{Rules: map[string]ast.InlineRule{
		"r": {Name: "r", Args: []ast.DoArg{{Name: "a", Kind: ast.StringArg, Value: "rule"}, {Name: "b", Kind: ast.NumberArg, Value: "1"}}},
	}}
	if got := ruleArgs(gc, ast.Node{Name: "n", Args: own}); !reflect.DeepEqual(got, own) {
		t.Errorf("no rule entry: got %+v", got)
	}
	want := []ast.DoArg{own[0], {Name: "b", Kind: ast.NumberArg, Value: "1"}}
	if got := ruleArgs(gc, ast.Node{Name: "r", Args: own}); !reflect.DeepEqual(got, want) {
		t.Errorf("merged: got %+v, want %+v", got, want)
	}
	if len(own) != 1 {
		t.Errorf("node args mutated: %+v", own)
	}
}
