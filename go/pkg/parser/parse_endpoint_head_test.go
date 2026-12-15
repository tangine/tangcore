//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseEndpointHead — a provides head parses with its spans; a missing keyword, name or trailing text is a coded error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseEndpointHead covers every branch of parseEndpointHead.
func TestParseEndpointHead(t *testing.T) {
	code := func(err error) string {
		var le *lineError
		if errors.As(err, &le) {
			return le.Code
		}
		return ""
	}
	ep, err := parseEndpointHead(item{Text: "provides `pay`", Line: 2, Col: 3}, "t.md")
	if err != nil || ep.Name != "pay" || ep.Col != 3 || ep.EndCol != 17 || ep.NameSpan != (ast.Span{Line: 2, Col: 12, EndLine: 2, EndCol: 17}) {
		t.Errorf("parseEndpointHead = %+v, %v", ep, err)
	}
	bad := map[string]string{
		"offers `pay`":         diag.CodeUnknownStatement,
		"provides pay":         diag.CodeSyntax,
		"provides `pay` today": diag.CodeTrailingText,
	}
	for in, want := range bad {
		if _, err := parseEndpointHead(item{Text: in, Line: 1}, "t.md"); code(err) != want {
			t.Errorf("parseEndpointHead(%q) = %v, want %s", in, err, want)
		}
	}
}
