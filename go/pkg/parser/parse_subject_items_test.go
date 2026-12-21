//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseSubjectItems — every Subject shape error, the removed single-name form and the success path
package parser

import (
	"errors"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestParseSubjectItems(t *testing.T) {
	sec := section{Name: "Subject", HeaderLine: 1}
	d, err := parseSubjectItems([]item{{Text: "this document is `t` of `p`", Line: 2, Col: 3}}, sec, "f.md")
	if err != nil || d.Subject != "t" || d.Package != "p" {
		t.Fatalf("expected t of p, got %q %q %v", d.Subject, d.Package, err)
	}
	if want := (ast.Span{Line: 2, Col: 3, EndLine: 2, EndCol: 30}); d.SubjectSpan != want {
		t.Errorf("SubjectSpan = %+v, want %+v", d.SubjectSpan, want)
	}
	if want := (ast.Span{Line: 2, Col: 20, EndLine: 2, EndCol: 23}); d.SubjectNameSpan != want {
		t.Errorf("SubjectNameSpan = %+v, want %+v", d.SubjectNameSpan, want)
	}
	if want := (ast.Span{Line: 2, Col: 27, EndLine: 2, EndCol: 30}); d.PackageSpan != want {
		t.Errorf("PackageSpan = %+v, want %+v", d.PackageSpan, want)
	}
	for _, tc := range []struct {
		items []item
		want  string
		code  string
	}{
		{nil, "f.md:1: tangdown:Subject requires", diag.CodeRequiredSection},
		{[]item{{Text: "this document is `t` of `p`", Line: 2}, {Text: "x", Line: 3}}, "f.md:3: tangdown:Subject takes exactly one item", diag.CodeRequiredSection},
		{[]item{{Text: "this document is `t` of `p`", Line: 2, Children: []item{{Text: "x", Line: 3}}}}, "f.md:3: unexpected nested item", ""},
		{[]item{{Text: "hello", Line: 2}}, "f.md:2: expected 'this document is `name` of `package`'", diag.CodeUnknownStatement},
		{[]item{{Text: "this document is t", Line: 2}}, "f.md:2: expected backtick-quoted document name", diag.CodeSyntax},
		{[]item{{Text: "this document is `t`", Line: 2}}, "f.md:2: the single-name subject 'this document is `t`' was removed; write 'this document is `t` of `<package>`'", diag.CodeRemovedForm},
		{[]item{{Text: "this document is `t` x", Line: 2}}, "f.md:2: expected 'of `package`' after the document name", diag.CodeSyntax},
		{[]item{{Text: "this document is `t` of p", Line: 2}}, "f.md:2: expected backtick-quoted package name after 'of'", diag.CodeSyntax},
		{[]item{{Text: "this document is `t` of `p` x", Line: 2}}, "f.md:2: unexpected trailing text", diag.CodeTrailingText},
	} {
		_, err := parseSubjectItems(tc.items, sec, "f.md")
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
			continue
		}
		var le *lineError
		if tc.code != "" && (!errors.As(err, &le) || le.Code != tc.code) {
			t.Errorf("%q: error %v, want code %q", tc.want, err, tc.code)
		}
	}
}
