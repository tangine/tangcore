//ff:func feature=tangdown type=parser control=selection
//ff:what renderExecKo — render an execution edge (do 한다/쓴다, undo 되돌린다, run 진행한다)
package ko

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderExecKo renders an execution edge back to its KO surface form by kind:
// the do statement (renderDoStmtKo: "`<node>` 면 [한 번만] [{이름: 값} 로] `<F>` (한다 |
// 해서 {이름: 맥락["k"]} 에 쓴다)"), "`<node>` 면 `<F>` 로 되돌린다" (undo), or "`<node>` 면
// `<case>` 진행한다" (run). The condition node comes first; a 확신 gate replaces the
// bare 면, and the undo 로(로/으로) is 받침-selected. Arguments/output belong to a do
// edge only; an undo/run edge carrying them is an error. It inverts parseExecKo.
func renderExecKo(e ast.Exec) (string, error) {
	if e.System != "" {
		return renderRefKo(ast.Ref{Alias: e.SystemAlias, Name: e.System}) + " 시스템을 실행한다", nil
	}
	if (len(e.Args) > 0 || len(e.Outputs) > 0) && e.Kind != ast.DoExec {
		return "", fmt.Errorf("ko: %s edge carries arguments/output; only a do edge takes them", e.Kind)
	}
	node := "`" + e.Node + "`"
	switch e.Kind {
	case ast.DoExec:
		return renderDoStmtKo(e)
	case ast.UndoExec:
		return node + " " + josaFor(e.Node, "이면", "면") + " " + renderRefKo(*e.Func) +
			" " + josaFor(e.Func.Name, "으로", "로") + " 되돌린다", nil
	case ast.RunExec:
		return node + " " + josaFor(e.Node, "이면", "면") + " `" + e.Case + "` 진행한다", nil
	default:
		return "", fmt.Errorf("ko: unknown ExecKind %d", int(e.Kind))
	}
}
