//ff:func feature=tangdown type=util control=selection
//ff:what emitProvides — dispatch a Provides statement (endpoint decl, require, run, check)
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitProvides routes a Provides coordinate: the endpoint declaration, a required
// field (owner = endpoint), a run edge (PropRuns) or a check edge (PropEvaluates);
// a do statement (slotKind 3) has no TOULMIN slot and is an explicit error.
// Runs/Checks are case names resolved through the pass-1 case map.
func emitProvides(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	if len(ref.Path) == 1 {
		return emitEndpointDecl(e, ref, elem.(ast.Endpoint), span)
	}
	owner := e.tt.byRef[tidKey(doc.StmtRef{Sec: tangine.SectionProvides, Path: ref.Path[:1]})]
	switch ref.Path[1] {
	case 0:
		return emitRequire(e, elem.(ast.Require), e.tt.byRef[tidKey(ref)], owner, span)
	case 1:
		return emitCaseEdge(e, tangine.PropRuns, owner, elem.(string), span)
	case 2:
		return emitCaseEdge(e, tangine.PropEvaluates, owner, elem.(string), span)
	case 3:
		return nil, fmt.Errorf("tangeul/stream: provides %q: a do statement cannot be encoded: GEUL TOULMIN has no slot for a provides do statement", e.ast.Provides[ref.Path[0]].Name)
	default:
		return nil, fmt.Errorf("tangeul/stream: unknown provides slotKind %d", ref.Path[1])
	}
}
