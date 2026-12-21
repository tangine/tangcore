//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitRuleArgs — a Rules host rule or a case node carrying {…} rule arguments is an explicit stream error
package stream

import (
	"strings"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitRuleArgs checks that emitRule and emitRuleNode reject rule
// arguments (InlineRule.Args / Node.Args) with the "rule arguments cannot be
// encoded" error instead of dropping them.
func TestEmitRuleArgs(t *testing.T) {
	args := []ast.DoArg{{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}
	ruleRef := doc.StmtRef{Sec: tangine.SectionRules, Path: []int{0}}
	rule := ast.InlineRule{Name: "pw ok", Using: &ast.Ref{Name: "f"}, Args: args}
	_, err := emitRule(testEnc(nodeTT(ruleRef, 1)), ruleRef, rule, tangine.Span{})
	if err == nil || !strings.Contains(err.Error(), `tangeul/stream: rule "pw ok": rule arguments cannot be encoded`) {
		t.Errorf("rule: err = %v", err)
	}
	nodeRef := doc.StmtRef{Sec: 5, Path: []int{0, 1, 0}}
	node := ast.Node{Name: "pw ok", Role: ast.GeneralRule, Using: &ast.Ref{Name: "f"}, Args: args}
	_, err = emitRuleNode(testEnc(nodeTT(nodeRef, 1)), nodeRef, node, tangine.Span{})
	if err == nil || !strings.Contains(err.Error(), `tangeul/stream: node "pw ok": rule arguments cannot be encoded`) {
		t.Errorf("node: err = %v", err)
	}
}
