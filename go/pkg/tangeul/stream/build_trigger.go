//ff:func feature=tango type=util control=sequence
//ff:what buildTrigger — append a tango:Internal trigger (kind from role, event/interval, until edge)
package stream

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildTrigger appends the ast.Internal a Trigger node declares: its kind from
// the role bits, the head label as the `on` event or `every` interval, and an
// `until` case from the until edge. Runs/checks are separate statements routed by
// this trigger's TID.
func buildTrigger(d *dec, tid toulmin.TID, name string, role toulmin.RoleCode, rel []toulmin.EdgePacket) (doc.StmtRef, error) {
	in := ast.Internal{Kind: ast.InternalKind(role)}
	if in.Kind == ast.OnEvent {
		in.Event = name
	} else {
		in.Interval = name
	}
	idx := len(d.ast.Internals)
	d.ast.Internals = append(d.ast.Internals, in)
	if e, ok := findRel(rel, toulmin.PropUntil); ok {
		deferName(d, toulmin.TID(e.DstTID), "internal until", func(n string) { d.ast.Internals[idx].Until = n })
	}
	d.trByTID[tid] = idx
	return doc.StmtRef{Sec: toulmin.SectionInternal, Path: []int{idx}}, nil
}
