//ff:func feature=tango type=parser control=sequence
//ff:what parseSubjectItem — read "this document is `d` of `p`" from the Subject item
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseSubjectItem reads "this document is `<document>` of `<package>`" from
// the Subject item, returning a Document holding only the document name
// (Subject), the package name and their spans, and the span of the subject
// statement. The removed single-name form "this document is `<x>`" is TGP-020
// pointing at the new form; a document name not followed by "of" is TGP-014.
func parseSubjectItem(it item, path string) (ast.Document, error) {
	rest, ok := takeKeyword(it.Text, "this document is")
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeUnknownStatement, "expected 'this document is `name` of `package`', got %q", it.Text)
	}
	name, rest, nameSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted document name")
	}
	if strings.TrimSpace(rest) == "" {
		return ast.Document{}, errAt(path, it.Line, diag.CodeRemovedForm, "the single-name subject 'this document is `%s`' was removed; write 'this document is `%s` of `<package>`'", name, name)
	}
	rest, ok = takeKeyword(rest, "of")
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeSyntax, "expected 'of `package`' after the document name, got %q", strings.TrimSpace(rest))
	}
	pkg, rest, pkgSpan, ok := takeBacktickAt(rest, it.at())
	if !ok {
		return ast.Document{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted package name after 'of'")
	}
	if strings.TrimSpace(rest) != "" {
		return ast.Document{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	col, endLine, endCol := stmtPos(it)
	stmt := ast.Span{Line: endLine, Col: col, EndLine: endLine, EndCol: endCol}
	return ast.Document{Subject: name, Package: pkg, SubjectSpan: stmt, PackageSpan: pkgSpan, SubjectNameSpan: nameSpan}, nil
}
