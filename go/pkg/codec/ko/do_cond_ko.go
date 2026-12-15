//ff:func feature=tango type=parser control=selection
//ff:what doCondKo — render a do statement's condition clause ('`X` 면', '`X` 이/가 아니면', a 확신 gate, or none)
package ko

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// doCondKo renders the condition clause that opens a do statement: nothing for
// an unconditional do (empty Node), else the condition case (`C`, or
// `별칭`.`C` with NodeAlias) followed by the bare
// 받침-selected 면/이면, the negated 이/가 아니면 (받침-selected) when Unless is
// set, or the 확신 gate (which replaces the 면). A gate or a negation without a
// condition name, and a negated condition with a gate, have no surface form and
// are errors.
func doCondKo(e ast.Exec) (string, error) {
	node := renderRefKo(ast.Ref{Alias: e.NodeAlias, Name: e.Node})
	switch {
	case e.Node == "" && (e.Unless || e.Certainty != nil):
		return "", fmt.Errorf("ko: do statement %s has a negation or certainty gate but no condition case", renderRefKo(*e.Func))
	case e.Node == "":
		return "", nil
	case e.Unless && e.Certainty != nil:
		return "", fmt.Errorf("ko: do statement %q 아니면 carries a certainty gate, which a negated condition does not take", e.Node)
	case e.Unless:
		return node + " " + josaFor(e.Node, "이", "가") + " 아니면", nil
	case e.Certainty == nil:
		return node + " " + josaFor(e.Node, "이면", "면"), nil
	default:
		gate, err := renderCertaintyKo(*e.Certainty)
		return node + " " + gate, err
	}
}
