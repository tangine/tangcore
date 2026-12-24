//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestGateWarning — no gate and in-range gates give no warning; never- and always-passing gates warn with the owner prefix
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestGateWarning(t *testing.T) {
	cases := []struct {
		gate *ast.Certainty
		want string
		ok   bool
	}{
		{nil, "", false},
		{&ast.Certainty{Op: "at least", Percent: 75}, "", false},
		{&ast.Certainty{Op: "at most", Percent: 50}, `g.md:3: warning: provides "p" gate 'if at most 50% certain' never passes: a handler fires only above 50% certain`, true},
		{&ast.Certainty{Op: "at least", Percent: 40}, `g.md:3: warning: provides "p" gate 'if at least 40% certain' always passes: a handler fires only above 50% certain`, true},
	}
	for _, c := range cases {
		e := ast.Exec{Kind: ast.DoExec, Node: "c", Certainty: c.gate, Line: 3}
		got, ok := gateWarning("g.md", `provides "p"`, e)
		if ok != c.ok || (ok && diag.List{got}.Error() != c.want) {
			t.Errorf("gateWarning(%+v) = %q, %v; want %q, %v", c.gate, diag.List{got}.Error(), ok, c.want, c.ok)
		}
	}
}
