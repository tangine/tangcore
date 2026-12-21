//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCheckCaseRuleArgs — nodes with valid (nested ctx refs included) or no args pass; the first node with a bad arg is named in the error
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckCaseRuleArgs(t *testing.T) {
	c := ast.Case{Name: "login", Nodes: []ast.Node{
		{Name: "plain", Line: 2},
		{Name: "matches", Args: []ast.DoArg{{Name: "hash", Kind: ast.CtxArg, Value: "user", Sub: "hash"}}, Line: 3},
		{Name: "nested", Args: []ast.DoArg{{Name: "o", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "k"}}}}, Line: 4},
	}}
	if err := checkCaseRuleArgs(c); err != nil {
		t.Fatalf("valid case rejected: %v", err)
	}
	c.Nodes = append(c.Nodes, ast.Node{Name: "bad", Line: 5, Args: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1e400"}}})
	err := checkCaseRuleArgs(c)
	if err == nil || !strings.HasPrefix(err.Error(), `gen: case "login" node "bad" line 5: rule argument "n": number 1e400`) {
		t.Errorf("got %v", err)
	}
}
