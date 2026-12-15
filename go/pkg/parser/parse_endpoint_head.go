//ff:func feature=tango type=parser control=sequence
//ff:what parseEndpointHead — read the "provides `name`" head of an endpoint block
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseEndpointHead reads "provides `<name>`" from an endpoint item and
// returns the endpoint with its name, line and positions; the body is the
// caller's (parseEndpointItem).
func parseEndpointHead(it item, path string) (ast.Endpoint, error) {
	rest, ok := takeKeyword(it.Text, "provides")
	if !ok {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'provides `name`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted endpoint name")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Endpoint{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	ep := ast.Endpoint{Name: name, Line: it.Line, NameSpan: nameSpan}
	ep.Col, ep.EndLine, ep.EndCol = stmtPos(it)
	return ep, nil
}
