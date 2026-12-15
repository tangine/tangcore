//ff:func feature=tango type=util control=selection
//ff:what buildFromEdge — append the AST element an edge-only statement declares and return its StmtRef
package stream

import (
	"errors"
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildFromEdge handles a statement whose only relation is a single edge (attack,
// supersede, exec, endpoint run/check, internal run/check) and returns its
// StmtRef. Attacks, supersedes and execs belong to the open case; runs and checks
// route through their owner's TID. A statement with several relation edges is a
// supersede priority chain (buildSupersedeChain). Exec building (with its
// forward `run` fixup) is delegated to buildExecEdge.
func buildFromEdge(d *dec, rel []toulmin.EdgePacket) (doc.StmtRef, error) {
	if len(rel) > 1 {
		return buildSupersedeChain(d, rel)
	}
	if len(rel) != 1 {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: edge statement must have exactly one relation edge, got %d", len(rel))
	}
	e := rel[0]
	switch e.Prop {
	case toulmin.PropAttacks:
		return buildAttack(d, e)
	case toulmin.PropSupersedes:
		if d.curCase < 0 {
			return doc.StmtRef{}, errors.New("tangeul/stream: supersede outside any case")
		}
		si := supersedeAt(d, d.curCase, toulmin.TID(e.Src), toulmin.TID(e.DstTID))
		return doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{d.curCase, 4, si}}, nil
	case toulmin.PropDo, toulmin.PropUndo, toulmin.PropRun:
		return buildExecEdge(d, e)
	case toulmin.PropRuns, toulmin.PropTriggers:
		return buildCaseRuns(d, e)
	case toulmin.PropEvaluates:
		return buildCheckEdge(d, e)
	default:
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: unexpected relation edge 0x%04X", uint16(e.Prop))
	}
}
