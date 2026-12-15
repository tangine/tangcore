//ff:func feature=tango type=parser control=sequence
//ff:what parseCaseHead — read the "in case of `name`" head of a case block
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseCaseHead reads "in case of `<name>`" from a case item and returns the
// case with its name, line and positions; the body is the caller's
// (parseCaseItem).
func parseCaseHead(it item, path string) (ast.Case, error) {
	rest, ok := takeKeyword(it.Text, "in case of")
	if !ok {
		rest, ok = takeKeyword(it.Text, "define the case of")
	}
	if !ok {
		return ast.Case{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'in case of `name`' or 'define the case of `name`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Case{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted case name")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Case{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	c := ast.Case{Name: name, Line: it.Line, NameSpan: nameSpan}
	c.Col, c.EndLine, c.EndCol = stmtPos(it)
	return c, nil
}
