//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseExecForm — do, undo and run statements match; "do not" and other text do not
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseExecForm covers every branch of parseExecForm.
func TestParseExecForm(t *testing.T) {
	cases := []struct {
		text    string
		matched bool
		kind    ast.ExecKind
	}{
		{"do `f` when `c`", true, ast.DoExec},
		{"undo `f` when `c`", true, ast.UndoExec},
		{"run `a` when `c`", true, ast.RunExec},
		{"do not `f`", false, 0},
		{"call `f`", false, 0},
	}
	for _, c := range cases {
		ex, matched, err := parseExecForm(item{Text: c.text, Line: 1}, "t.md")
		if matched != c.matched || err != nil || (matched && ex.Kind != c.kind) {
			t.Errorf("parseExecForm(%q) = %+v, %v, %v; want matched=%v kind %v", c.text, ex, matched, err, c.matched, c.kind)
		}
	}
}
