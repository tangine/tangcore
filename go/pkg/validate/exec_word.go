//ff:func feature=tangdown type=validator control=selection
//ff:what execWord — the surface keyword of an ExecKind (do/undo/run) for messages
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// execWord returns the English surface keyword of kind for diagnostics: "do",
// "undo", or "run" ("exec" for an unknown kind).
func execWord(kind ast.ExecKind) string {
	switch kind {
	case ast.DoExec:
		return "do"
	case ast.UndoExec:
		return "undo"
	case ast.RunExec:
		return "run"
	default:
		return "exec"
	}
}
