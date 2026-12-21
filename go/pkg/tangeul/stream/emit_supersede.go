//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what emitSupersede — encode a supersede edge, or every expanded edge of a priority chain head
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitSupersede encodes a supersede edge (superseder -> superseded, §6.2) whose
// endpoints are in-case rule nodes resolved through the pass-1 name map. A
// chain head (non-empty Chain, the `supersede in order:` sugar) owns the whole
// source line, so its statement carries every expanded pair edge in canonical
// order under one span; the reader rebuilds the chain from that edge run. An
// undeclared node is a hard error.
func emitSupersede(e *enc, ref doc.StmtRef, s ast.Supersede, span tangine.Span) ([]core.Word, error) {
	caseIdx := ref.Path[0]
	edges := []ast.Supersede{s}
	if len(s.Chain) > 0 {
		edges = expandChain(s.Chain)
	}
	var body []core.Word
	for _, x := range edges {
		pkt, err := supersedePacket(e, caseIdx, caseLabel(e, caseIdx), x, span)
		if err != nil {
			return nil, err
		}
		appendEdge(e, &body, pkt)
	}
	return body, nil
}
