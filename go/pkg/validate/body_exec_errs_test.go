//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestBodyExecErrs — bodyExecErrs reports non-do kinds, unless/gate without a condition, and unless with a gate
package validate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestBodyExecErrs covers each bodyExecErrs report and a clean do statement.
func TestBodyExecErrs(t *testing.T) {
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	f := &ast.Ref{Name: "f"}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: f, Node: "c", Line: 2}, ""},
		{ast.Exec{Kind: ast.DoExec, Func: f, Line: 2}, ""},
		{ast.Exec{Kind: ast.UndoExec, Func: f, Node: "c", Line: 2}, `t.md:2: provides "p": undo statements are not accepted in a body`},
		{ast.Exec{Kind: ast.DoExec, Func: f, Unless: true, Line: 2}, "unconditional do is marked unless"},
		{ast.Exec{Kind: ast.DoExec, Func: f, Certainty: gate, Line: 2}, "unconditional do carries a certainty gate"},
		{ast.Exec{Kind: ast.DoExec, Func: f, Node: "c", Unless: true, Certainty: gate, Line: 2}, "do unless `c` carries a certainty gate"},
	}
	for _, c := range cases {
		got := fmt.Sprint(bodyExecErrs("t.md", ownedExec{`provides "p"`, c.e}))
		if (c.want == "") != (got == "[]") || !strings.Contains(got, c.want) {
			t.Errorf("bodyExecErrs(%+v) = %s, want %q", c.e, got, c.want)
		}
	}
}
