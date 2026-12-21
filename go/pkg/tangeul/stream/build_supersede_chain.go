//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what buildSupersedeChain — rebuild a supersede priority chain from its statement's pair-edge run
package stream

import (
	"errors"
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildSupersedeChain decodes a statement holding several relation edges: the
// only such statement is a `supersede in order:` chain head, whose edges are
// the chain's full pair expansion in canonical order. It recovers the chain's
// nodes, requires the edges to be exactly that expansion, appends every edge
// to the open case (the head carrying Chain, as the parsers produce) and
// returns the head's StmtRef. Names are resolved by Edge Id, so the chain may
// precede its nodes.
func buildSupersedeChain(d *dec, rel []tangine.EdgePacket) (doc.StmtRef, error) {
	n := chainSize(len(rel))
	if n == 0 {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: edge statement must have exactly one relation edge, got %d", len(rel))
	}
	if d.curCase < 0 {
		return doc.StmtRef{}, errors.New("tangeul/stream: supersede chain outside any case")
	}
	tids := chainTIDs(rel, n)
	if err := checkChainEdges(rel, tids); err != nil {
		return doc.StmtRef{}, err
	}
	ci := d.curCase
	si := len(d.ast.Cases[ci].Supersedes)
	for _, e := range rel {
		supersedeAt(d, ci, tangine.TID(e.Src), tangine.TID(e.DstTID))
	}
	deferChain(d, ci, si, tids)
	return doc.StmtRef{Sec: tangine.SectionCases, Path: []int{ci, 4, si}}, nil
}
