//ff:func feature=tango type=util control=sequence
//ff:what buildCheckEdge — route an evaluates edge to an endpoint check or an internal check
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildCheckEdge routes an evaluates edge (PropEvaluates) by its src node type: an
// endpoint check appends to Provides[i].Checks, an internal (trigger) check
// appends to Internals[i].Checks. The dst is the checked case name (filled
// through deferName). An owner the stream never declared is an error.
func buildCheckEdge(d *dec, e toulmin.EdgePacket) (doc.StmtRef, error) {
	src := toulmin.TID(e.Src)
	if ei, ok := d.epByTID[src]; ok {
		ci := len(d.ast.Provides[ei].Checks)
		d.ast.Provides[ei].Checks = append(d.ast.Provides[ei].Checks, "")
		deferName(d, toulmin.TID(e.DstTID), "endpoint check", func(n string) { d.ast.Provides[ei].Checks[ci] = n })
		return doc.StmtRef{Sec: toulmin.SectionProvides, Path: []int{ei, 2, ci}}, nil
	}
	ii, ok := d.trByTID[src]
	if !ok {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: check edge owner %d is not a declared endpoint or internal trigger", src)
	}
	ci := len(d.ast.Internals[ii].Checks)
	d.ast.Internals[ii].Checks = append(d.ast.Internals[ii].Checks, "")
	deferName(d, toulmin.TID(e.DstTID), "internal check", func(n string) { d.ast.Internals[ii].Checks[ci] = n })
	return doc.StmtRef{Sec: toulmin.SectionInternal, Path: []int{ii, 2, ci}}, nil
}
