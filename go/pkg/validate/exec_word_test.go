//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestExecWord — each ExecKind maps to its surface keyword, an unknown kind to "exec"
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestExecWord(t *testing.T) {
	cases := []struct {
		kind ast.ExecKind
		want string
	}{
		{ast.DoExec, "do"},
		{ast.UndoExec, "undo"},
		{ast.RunExec, "run"},
		{ast.ExecKind(99), "exec"},
	}
	for _, c := range cases {
		if got := execWord(c.kind); got != c.want {
			t.Errorf("execWord(%v) = %q, want %q", c.kind, got, c.want)
		}
	}
}
