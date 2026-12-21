//ff:func feature=tangdown type=util control=sequence
//ff:what supersedePacket — resolve one supersede edge's endpoints in its case into an EdgePacket
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// supersedePacket resolves s's superseder and superseded through the pass-1
// per-case node map of case caseIdx and returns the edge (Src = superseder,
// DstTID = superseded, no order reversal) carrying span. An endpoint that is not
// a node of the case is a hard error naming the case and the edge.
func supersedePacket(e *enc, caseIdx int, caseName string, s ast.Supersede, span tangine.Span) (tangine.EdgePacket, error) {
	superseder, ok := e.tt.nodeByCase[nodeKey(caseIdx, s.Superseder)]
	if !ok {
		return tangine.EdgePacket{}, fmt.Errorf("tangeul/stream: case %q: supersede `%s` supersedes `%s` references undeclared node %q", caseName, s.Superseder, s.Superseded, s.Superseder)
	}
	superseded, ok := e.tt.nodeByCase[nodeKey(caseIdx, s.Superseded)]
	if !ok {
		return tangine.EdgePacket{}, fmt.Errorf("tangeul/stream: case %q: supersede `%s` supersedes `%s` references undeclared node %q", caseName, s.Superseder, s.Superseded, s.Superseded)
	}
	return tangine.EdgePacket{Prop: tangine.PropSupersedes, Src: tangine.TID(superseder), DstTID: tangine.TID(superseded), Span: span}, nil
}
