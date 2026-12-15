//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseSubjectItem — a subject parses with its spans; each malformed subject is a coded error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseSubjectItem covers every branch of parseSubjectItem.
func TestParseSubjectItem(t *testing.T) {
	code := func(err error) string {
		var le *lineError
		if errors.As(err, &le) {
			return le.Code
		}
		return ""
	}
	text := "this document is `order` of `shop`"
	d, err := parseSubjectItem(item{Text: text, Line: 2, Col: 3}, "t.md")
	if err != nil || d.Subject != "order" || d.Package != "shop" || d.SubjectSpan != (ast.Span{Line: 2, Col: 3, EndLine: 2, EndCol: 3 + len(text)}) ||
		d.SubjectNameSpan != (ast.Span{Line: 2, Col: 20, EndLine: 2, EndCol: 27}) || d.PackageSpan != (ast.Span{Line: 2, Col: 31, EndLine: 2, EndCol: 37}) {
		t.Errorf("parseSubjectItem = %+v, %v", d, err)
	}
	bad := map[string]string{
		"this is `order`":                          diag.CodeUnknownStatement,
		"this document is order":                   diag.CodeSyntax,
		"this document is `order`":                 diag.CodeRemovedForm,
		"this document is `order` in `shop`":       diag.CodeSyntax,
		"this document is `order` of shop":         diag.CodeSyntax,
		"this document is `order` of `shop` today": diag.CodeTrailingText,
	}
	for in, want := range bad {
		if _, err := parseSubjectItem(item{Text: in, Line: 1}, "t.md"); code(err) != want {
			t.Errorf("parseSubjectItem(%q) = %v, want %s", in, err, want)
		}
	}
}
