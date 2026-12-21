//ff:func feature=tangdown type=parser control=sequence
//ff:what parseExecForm — dispatch a case-body item to do/undo/run edge parsing
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseExecForm dispatches exec_decl to do_edge, undo_edge, or run_edge. A
// "do" immediately followed by "not" is a don't-edge, not a do-edge, and is
// left for parseAttackItem to handle (ok=false here).
func parseExecForm(it item, path string) (ast.Exec, bool, error) {
	if rest, ok := takeKeyword(it.Text, "do"); ok {
		if _, isNot := takeKeyword(rest, "not"); isNot {
			return ast.Exec{}, false, nil
		}
		return parseDoExec(rest, it.at(), path)
	}
	if rest, ok := takeKeyword(it.Text, "undo"); ok {
		return parseUndoExec(rest, it.at(), path)
	}
	if rest, ok := takeKeyword(it.Text, "run"); ok {
		return parseRunExec(rest, it.Line, path)
	}
	return ast.Exec{}, false, nil
}
