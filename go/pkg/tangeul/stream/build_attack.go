//ff:func feature=tangdown type=util control=sequence
//ff:what buildAttack — append an ATTACKS edge to the open case, names resolved by Edge Id and force kept
package stream

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildAttack appends the defeat edge e to the open case: attacker (Src) and
// target (DstTID) names come through deferName, so the edge may precede its
// nodes; an F_FORCE value becomes an explicit Force (even 1), and no F_FORCE
// leaves Force nil (the `don't` form). An attack outside a case is an error.
func buildAttack(d *dec, e tangine.EdgePacket) (doc.StmtRef, error) {
	if d.curCase < 0 {
		return doc.StmtRef{}, errors.New("tangeul/stream: attack outside any case")
	}
	var a ast.Attack
	if e.Force != nil {
		f := e.Force.Float()
		a.Force = &f
	}
	ci := d.curCase
	ai := len(d.ast.Cases[ci].Attacks)
	d.ast.Cases[ci].Attacks = append(d.ast.Cases[ci].Attacks, a)
	deferName(d, tangine.TID(e.Src), "attack", func(n string) { d.ast.Cases[ci].Attacks[ai].Attacker = n })
	deferName(d, tangine.TID(e.DstTID), "attack", func(n string) { d.ast.Cases[ci].Attacks[ai].Target = n })
	return doc.StmtRef{Sec: tangine.SectionCases, Path: []int{ci, 2, ai}}, nil
}
