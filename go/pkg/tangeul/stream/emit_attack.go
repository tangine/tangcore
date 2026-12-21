//ff:func feature=tangdown type=util control=sequence
//ff:what emitAttack — encode a defeat edge as an ATTACKS LINK (F_FORCE + SIGNED-DECIMAL force when explicit)
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitAttack encodes a defeat edge (attacker -> target, §6.2) whose endpoints are
// in-case rule nodes resolved through the pass-1 name map. An explicit force
// (Attack.Force non-nil, even 1) sets F_FORCE and carries the force as a
// SIGNED-DECIMAL slot; the omitted form leaves F_FORCE off (force 1). An
// undeclared node or a force outside [0, 1] is a hard error.
func emitAttack(e *enc, ref doc.StmtRef, a ast.Attack, span tangine.Span) ([]core.Word, error) {
	if a.Support {
		return nil, fmt.Errorf("tangeul/stream: supports edge %q -> %q has no binary encoding", a.Attacker, a.Target)
	}
	caseIdx := ref.Path[0]
	attacker, ok := e.tt.nodeByCase[nodeKey(caseIdx, a.Attacker)]
	if !ok {
		return nil, fmt.Errorf("tangeul/stream: case %q: don't `%s` when `%s` references undeclared node %q", caseLabel(e, caseIdx), a.Target, a.Attacker, a.Attacker)
	}
	target, ok := e.tt.nodeByCase[nodeKey(caseIdx, a.Target)]
	if !ok {
		return nil, fmt.Errorf("tangeul/stream: case %q: don't `%s` when `%s` references undeclared node %q", caseLabel(e, caseIdx), a.Target, a.Attacker, a.Target)
	}
	ep := tangine.EdgePacket{Prop: tangine.PropAttacks, Src: tangine.TID(attacker), DstTID: tangine.TID(target), Span: span}
	if a.Force != nil {
		v, err := tangine.VFixFromFloat(*a.Force)
		if err != nil {
			return nil, err
		}
		ep.Flags |= tangine.EdgeFlagForce
		ep.Force = &v
	}
	var body []core.Word
	appendEdge(e, &body, ep)
	return body, nil
}
