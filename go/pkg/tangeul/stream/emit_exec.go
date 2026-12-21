//ff:func feature=tangdown type=util control=selection
//ff:what emitExecStmt — encode a do/undo/run execution edge (once flag, confidence gate, dst)
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/codebook"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitExecStmt encodes an ast.Exec as its execution Edge (§6): the PropCode
// follows the ExecKind, the src is the `when <node>` trigger, `once` and the
// confidence gate ride as flags, and the dst is a Func node (do/undo) or the
// target case TID (run). An undeclared trigger or run target is a hard error, and
// so are do arguments/output: the TOULMIN edge record has no slot to carry them.
func emitExecStmt(e *enc, ref doc.StmtRef, x ast.Exec, span tangine.Span) ([]core.Word, error) {
	trigger, ok := e.tt.nodeByCase[nodeKey(ref.Path[0], x.Node)]
	if !ok {
		return nil, fmt.Errorf("tangeul/stream: case %q: %s exec `when` references undeclared node %q", caseLabel(e, ref.Path[0]), x.Kind, x.Node)
	}
	prop, err := codebook.ExecPropCode(x.Kind)
	if err != nil {
		return nil, err
	}
	if len(x.Args) > 0 || len(x.Outputs) > 0 {
		return nil, fmt.Errorf("tangeul/stream: case %q: %s exec when `%s` has arguments/output, which cannot be encoded: GEUL TOULMIN has no slot for do arguments/output", caseLabel(e, ref.Path[0]), x.Kind, x.Node)
	}
	ep, err := execFlags(x)
	if err != nil {
		return nil, err
	}
	ep.Prop, ep.Src, ep.Span = prop, tangine.TID(trigger), span
	var pre, body []core.Word
	switch x.Kind {
	case ast.DoExec, ast.UndoExec:
		if x.Func == nil {
			return nil, fmt.Errorf("tangeul/stream: case %q: %s exec when `%s` missing function reference", caseLabel(e, ref.Path[0]), x.Kind, x.Node)
		}
		fTID, err := emitFuncRef(e, &pre, &body, *x.Func, span)
		if err != nil {
			return nil, err
		}
		ep.DstFunc = &tangine.FuncRef{Alias: tangine.TID(fTID)}
	case ast.RunExec:
		dst, ok := e.tt.caseByName[x.Case]
		if !ok {
			return nil, fmt.Errorf("tangeul/stream: case %q: run `%s` when `%s` references undeclared case %q", caseLabel(e, ref.Path[0]), x.Case, x.Node, x.Case)
		}
		ep.DstTID = tangine.TID(dst)
	}
	appendEdge(e, &body, ep)
	return append(pre, body...), nil
}
