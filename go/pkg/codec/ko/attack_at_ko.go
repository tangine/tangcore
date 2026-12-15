//ff:func feature=tango type=parser control=sequence
//ff:what attackAtKo — fills a matched defeat edge's names, statement position and name spans
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// attackAtKo returns a (its Force already set) with the attacker and target
// of caps, their spans in it, and the statement position of it.
func attackAtKo(a ast.Attack, caps map[string][]tokKo, it scan.Item) ast.Attack {
	a.Attacker, a.Target = caps["attacker"][0].Parts[0], caps["target"][0].Parts[0]
	a.AttackerSpan, a.TargetSpan = tokSpanKo(it, caps["attacker"][0]), tokSpanKo(it, caps["target"][0])
	a.Line, a.Col, a.EndLine, a.EndCol = stmtPosKo(it)
	return a
}
