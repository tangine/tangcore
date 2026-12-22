//ff:func feature=tangdown type=parser control=sequence
//ff:what parseBodyDo — parse a provides/internal body item as a do statement (run/check/undo rejected)
package parser

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// parseBodyDo parses child, an item of a provides or internal body (owner is
// the message prefix, e.g. `provides "x"`), as a do statement. A body never
// calls a case explicitly — naming a case in a do statement's condition is the
// judgment — so "run"/"check" are errors; undo is recognized but not accepted;
// anything else is unrecognized.
func parseBodyDo(child item, owner, path string) (ast.Exec, error) {
	if m := systemRun.FindStringSubmatch(child.Text); m != nil {
		return ast.Exec{SystemAlias: m[1], System: m[2], Line: child.Line, Col: child.Col}, nil
	}
	if _, _, ok, _ := parseRunCheckItem(child, path); ok {
		return ast.Exec{}, errAt(path, child.Line, diag.CodeRemovedForm, "%s: run/check statements are not accepted in a body; name the case in a do statement's condition", owner)
	}
	exec, ok, err := parseExecItem(child, path)
	if err != nil {
		return ast.Exec{}, err
	}
	if !ok {
		return ast.Exec{}, errAt(path, child.Line, diag.CodeUnknownStatement, "%s: unrecognized statement: %q", owner, child.Text)
	}
	if exec.Kind != ast.DoExec {
		return ast.Exec{}, errAt(path, child.Line, diag.CodeRemovedForm, "%s: undo is not accepted in a body", owner)
	}
	return exec, nil
}
