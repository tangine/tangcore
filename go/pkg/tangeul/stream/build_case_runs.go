//ff:func feature=tangdown type=util control=sequence
//ff:what buildCaseRuns — append an endpoint `run` or internal `run` case target to its owner
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildCaseRuns routes a runs edge (endpoint owner, PropRuns) or a triggers
// edge (internal owner, PropTriggers) to its owner by the src Edge Id and
// appends the target case name (filled through deferName). An owner the
// stream never declared is an error, not a silent append to entry 0.
func buildCaseRuns(d *dec, e tangine.EdgePacket) (doc.StmtRef, error) {
	src := tangine.TID(e.Src)
	if e.Prop == tangine.PropRuns {
		ei, ok := d.epByTID[src]
		if !ok {
			return doc.StmtRef{}, fmt.Errorf("tangeul/stream: run edge owner %d is not a declared endpoint", src)
		}
		ri := len(d.ast.Provides[ei].Runs)
		d.ast.Provides[ei].Runs = append(d.ast.Provides[ei].Runs, "")
		deferName(d, tangine.TID(e.DstTID), "endpoint run", func(n string) { d.ast.Provides[ei].Runs[ri] = n })
		return doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 1, ri}}, nil
	}
	ii, ok := d.trByTID[src]
	if !ok {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: run edge owner %d is not a declared internal trigger", src)
	}
	ri := len(d.ast.Internals[ii].Runs)
	d.ast.Internals[ii].Runs = append(d.ast.Internals[ii].Runs, "")
	deferName(d, tangine.TID(e.DstTID), "internal run", func(n string) { d.ast.Internals[ii].Runs[ri] = n })
	return doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{ii, 1, ri}}, nil
}
