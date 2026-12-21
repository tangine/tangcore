//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseRuleArgs — a case node's using-with and a Rules host entry's uses-with carry {…} rule arguments into Node.Args / InlineRule.Args
package parser

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseRuleArgs checks that the with clause's {…} block lands in
// Node.Args (parseNodeItem → applyNodeSource) and InlineRule.Args
// (parseInlineRuleItem) while the terms stay in With.
func TestParseRuleArgs(t *testing.T) {
	args := []ast.DoArg{
		{Name: "password-hash", Kind: ast.CtxArg, Value: "user", Sub: "password-hash"},
		{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"},
	}
	block := "{password-hash: ctx[\"user\"][\"password-hash\"], password: ctx[\"request\"][\"password\"]}"
	n, ok, err := parseNodeItem(item{Text: "`ok` is a general rule using `auth`.`VerifyPassword` with `blocklist` and " + block + ", level fail", Line: 4}, "t.md")
	if !ok || err != nil || !reflect.DeepEqual(n.Args, args) || !reflect.DeepEqual(n.With, []string{"blocklist"}) || n.Level != ast.LevelFail {
		t.Errorf("node = %+v, %v, %v", n, ok, err)
	}
	r, err := parseInlineRuleItem(item{Text: "`ok` uses `auth`.`VerifyPassword` with " + block, Line: 5}, "t.md")
	if err != nil || !reflect.DeepEqual(r.Args, args) || r.With != nil || r.Using == nil {
		t.Errorf("rule = %+v, %v", r, err)
	}
}
