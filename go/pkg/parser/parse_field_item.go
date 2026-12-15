//ff:func feature=tango type=parser control=sequence
//ff:what parseFieldItem — parse a StructDef field ("has `f` as Type")
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseFieldItem parses "has `<field>` as <Type>".
func parseFieldItem(it item, path string) (ast.Field, error) {
	rest, ok := takeKeyword(it.Text, "has")
	if !ok {
		return ast.Field{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'has `field` as Type', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Field{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted field name after 'has'")
	}
	rest, ok = takeKeyword(rest, "as")
	if !ok {
		return ast.Field{}, errAt(path, it.Line, diag.CodeSyntax, "expected 'as Type' after field name")
	}
	typ, rest, ok := parseTypeRef(rest)
	if !ok {
		return ast.Field{}, errAt(path, it.Line, diag.CodeSyntax, "expected type after 'as'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Field{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	if err := rejectChildren(it, path); err != nil {
		return ast.Field{}, err
	}
	f := ast.Field{Name: name, Type: typ, Line: it.Line, NameSpan: nameSpan}
	f.Col, f.EndLine, f.EndCol = stmtPos(it)
	return f, nil
}
