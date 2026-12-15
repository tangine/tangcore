//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseCaseHead — a case head parses with its spans; a missing keyword, name or trailing text is a coded error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestParseCaseHead covers every branch of parseCaseHead.
func TestParseCaseHead(t *testing.T) {
	c, err := parseCaseHead(item{Text: "in case of `ok`", Line: 2, Col: 3}, "t.md")
	if err != nil || c.Name != "ok" || c.Line != 2 || c.Col != 3 || c.EndCol != 18 || c.NameSpan != (ast.Span{Line: 2, Col: 14, EndLine: 2, EndCol: 18}) {
		t.Errorf("parseCaseHead = %+v, %v", c, err)
	}
	code := func(err error) string {
		var le *lineError
		if errors.As(err, &le) {
			return le.Code
		}
		return ""
	}
	bad := map[string]string{
		"case `ok`":           diag.CodeUnknownStatement,
		"in case of ok":       diag.CodeSyntax,
		"in case of `ok` now": diag.CodeTrailingText,
	}
	for in, want := range bad {
		if _, err := parseCaseHead(item{Text: in, Line: 1}, "t.md"); code(err) != want {
			t.Errorf("parseCaseHead(%q) = %v, want %s", in, err, want)
		}
	}
}
