//ff:func feature=tangdown type=util control=sequence
//ff:what emitInternal — dispatch a tangdown:Internal statement (trigger decl, run, check; do rejected)
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitInternal routes a tangdown:Internal coordinate: the trigger head declaration,
// or a run (PropTriggers) or check (PropEvaluates) edge to a case. Runs and
// Checks are separate statements routed by the trigger's TID as the edge src.
func emitInternal(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	if len(ref.Path) == 1 {
		return emitInternalDecl(e, ref, elem.(ast.Internal), span)
	}
	if ref.Path[1] == 3 {
		return nil, fmt.Errorf("tangeul/stream: internal line %d: a do statement cannot be encoded: GEUL TOULMIN has no slot for an internal do statement", e.ast.Internals[ref.Path[0]].Line)
	}
	owner := e.tt.byRef[tidKey(doc.StmtRef{Sec: tangine.SectionInternal, Path: ref.Path[:1]})]
	prop := tangine.PropTriggers
	if ref.Path[1] == 2 {
		prop = tangine.PropEvaluates
	}
	return emitCaseEdge(e, prop, owner, elem.(string), span)
}
