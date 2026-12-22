//ff:func feature=tangdown type=parser control=selection
//ff:what renderExec — render an execution edge (do [once] [with] [into] when, undo, run)
package en

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderExec renders an execution edge back to its surface form by kind:
// "do <ref> [once] [with {…}] [into {name: ctx["k"], …}] [when `<node>` [if <op> N% certain] |
// unless `<node>`]" (the condition by renderDoCond)
// (the with/into clauses by renderDoTail), "undo <ref> when `<node>`", or
// "run `<case>` when `<node>`". Arguments/output belong to a do edge only; an
// undo/run edge carrying them is an error. It inverts
// parseDoExec/parseUndoExec/parseRunExec.
func renderExec(e ast.Exec) (string, error) {
	if e.System != "" {
		return "execute system " + renderRef(ast.Ref{Alias: e.SystemAlias, Name: e.System}), nil
	}
	if (len(e.Args) > 0 || len(e.Outputs) > 0) && e.Kind != ast.DoExec {
		return "", fmt.Errorf("en: %s edge carries arguments/output; only a do edge takes them", e.Kind)
	}
	switch e.Kind {
	case ast.DoExec:
		s := "do " + renderRef(*e.Func)
		if e.Once {
			s += " once"
		}
		tail, err := renderDoTail(e)
		if err != nil {
			return "", err
		}
		cond, err := renderDoCond(e)
		if err != nil {
			return "", err
		}
		return s + tail + cond, nil
	case ast.UndoExec:
		return "undo " + renderRef(*e.Func) + " when `" + e.Node + "`", nil
	case ast.RunExec:
		return "run `" + e.Case + "` when `" + e.Node + "`", nil
	default:
		return "", fmt.Errorf("en: unknown ExecKind %d", int(e.Kind))
	}
}
