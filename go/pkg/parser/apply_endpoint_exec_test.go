//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestApplyEndpointExec — conditional and unconditional do statements are appended; a do syntax error, a run/check, an undo, and a non-exec statement are errors
package parser

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestApplyEndpointExec(t *testing.T) {
	ep := ast.Endpoint{Name: "p"}
	if err := applyEndpointExec(&ep, item{Text: "do `f` once unless `c`", Line: 2}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := applyEndpointExec(&ep, item{Text: "do `g` once", Line: 3}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ep.Execs) != 2 || ep.Execs[0].Kind != ast.DoExec || !ep.Execs[0].Unless || !ep.Execs[0].Once || ep.Execs[0].Line != 2 {
		t.Fatalf("unexpected Execs %+v", ep.Execs)
	}
	if e := ep.Execs[1]; e.Node != "" || e.Unless || !e.Once || e.Line != 3 {
		t.Fatalf("unconditional do = %+v", e)
	}
	for _, tc := range []struct{ text, want string }{
		{"do `f` sometime `c`", "f.md:4: expected 'when' or 'unless' in do edge"},
		{"run `c`", `f.md:4: provides "p": run/check statements are not accepted in a body; name the case in a do statement's condition`},
		{"undo `f` when `c`", `f.md:4: provides "p": undo is not accepted in a body`},
		{"`x` is a general rule", "f.md:4: provides \"p\": unrecognized statement: \"`x` is a general rule\""},
	} {
		err := applyEndpointExec(&ep, item{Text: tc.text, Line: 4}, "f.md")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %q, got %v", tc.text, tc.want, err)
		}
	}
	if len(ep.Execs) != 2 {
		t.Fatalf("rejected statements must not be appended: %+v", ep.Execs)
	}
}
