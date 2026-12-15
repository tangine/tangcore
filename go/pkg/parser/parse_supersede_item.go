//ff:func feature=tango type=parser control=sequence
//ff:what parseSupersedeItem — parse a "`superseder` supersedes `superseded`" edge
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseSupersedeItem parses edge_decl: NAME "supersedes" NAME. It returns
// ok=false (no error) when the item is not a supersede edge, so the caller
// can try the other case-body forms next.
func parseSupersedeItem(it item, path string) (ast.Supersede, bool, error) {
	superseder, rest, supersederSpan, ok := takeBacktickAt(it.Text, it.at())
	if !ok {
		return ast.Supersede{}, false, nil
	}
	rest, ok = takeKeyword(rest, "supersedes")
	if !ok {
		return ast.Supersede{}, false, nil
	}
	superseded, rest, supersededSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Supersede{}, true, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted target after 'supersedes'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Supersede{}, true, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	s := ast.Supersede{Superseder: superseder, Superseded: superseded, Line: it.Line, SupersederSpan: supersederSpan, SupersededSpan: supersededSpan}
	s.Col, s.EndLine, s.EndCol = stmtPos(it)
	return s, true, nil
}
