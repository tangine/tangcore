//ff:func feature=tangdown type=util control=sequence
//ff:what emitRule — encode a Rules host rule (RULE-DECLARE node with host attrs + label); rule arguments are rejected
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitRule encodes a Rules-section host rule: the RULE-DECLARE node — carrying
// its function, `with` specs and `grounded on` facts — and its name label. The
// rule has no open case, which is how the reader tells a Rules rule from an
// in-case rule node. A host rule carrying {…} rule arguments (Args) is an
// error: the stream has no slot for them.
func emitRule(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	rule := elem.(ast.InlineRule)
	if len(rule.Args) > 0 {
		return nil, fmt.Errorf("tangeul/stream: rule %q: rule arguments cannot be encoded: GEUL TOULMIN has no slot for rule arguments", rule.Name)
	}
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	p := tangine.NodePacket{TID: self, Type: tangine.NodeRule, Span: span}
	if err := attachRuleAttrs(e, &pre, &body, rule.Using, rule.With, rule.Grounds, span, &p); err != nil {
		return nil, err
	}
	appendNode(e, &body, p)
	appendLabel(e, &pre, &body, self, rule.Name, span)
	return append(pre, body...), nil
}
