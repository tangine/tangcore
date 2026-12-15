//ff:func feature=tango type=parser control=sequence
//ff:what parseInternalHead — parse an Internal item's "on"/"every" trigger head
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseInternalHead parses the trigger portion of an Internal item, before
// its nested run/check children: "on <event>" or "every <interval> [until `case`]".
func parseInternalHead(it item, path string) (ast.Internal, error) {
	if rest, ok := takeKeyword(it.Text, "on"); ok {
		event := strings.TrimSpace(rest)
		if event == "" {
			return ast.Internal{}, errAt(path, it.Line, diag.CodeSyntax, "expected event after 'on'")
		}
		in := ast.Internal{Kind: ast.OnEvent, Event: event, Line: it.Line}
		in.Col, in.EndLine, in.EndCol = stmtPos(it)
		return in, nil
	}
	if rest, ok := takeKeyword(it.Text, "every"); ok {
		interval, until, err := parseEveryClause(rest, path, it.Line)
		if err != nil {
			return ast.Internal{}, err
		}
		in := ast.Internal{Kind: ast.EveryTick, Interval: interval, Until: until, Line: it.Line}
		in.Col, in.EndLine, in.EndCol = stmtPos(it)
		return in, nil
	}
	return ast.Internal{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'on <event>' or 'every <interval>', got %q", it.Text)
}
