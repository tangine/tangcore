//ff:func feature=tango type=parser control=sequence
//ff:what parseUndoExec — parse "FUNC_REF when NAME" for an undo compensation edge
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseUndoExec parses undo_edge (the "undo" keyword already consumed).
func parseUndoExec(rest string, at textAt, path string) (ast.Exec, bool, error) {
	ref, rest, ok := parseRefAt(rest, at)
	if !ok {
		return ast.Exec{}, true, errAt(path, at.line, diag.CodeSyntax, "expected function reference after 'undo'")
	}
	rest, ok = takeKeyword(rest, "when")
	if !ok {
		return ast.Exec{}, true, errAt(path, at.line, diag.CodeSyntax, "expected 'when' in undo edge")
	}
	node, rest, condSpan, ok := takeBacktickAt(rest, at)
	if !ok {
		return ast.Exec{}, true, errAt(path, at.line, diag.CodeSyntax, "expected backtick-quoted node name after 'when'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Exec{}, true, errAt(path, at.line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return ast.Exec{Kind: ast.UndoExec, Func: &ref, Node: node, Line: at.line, CondSpan: condSpan}, true, nil
}
