//ff:func feature=tangdown type=util control=sequence
//ff:what TestBodySteps — required lines and do statements merge in source line order
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBodySteps(t *testing.T) {
	reqs := []ast.Require{{Field: "a", Line: 2}, {Field: "b", Line: 5}}
	execs := []ast.Exec{{Node: "x", Line: 3}, {Node: "y", Line: 6}}
	got := bodySteps(reqs, execs)
	if len(got) != 4 || got[0].Require.Field != "a" || got[1].Exec.Node != "x" || got[2].Require.Field != "b" || got[3].Exec.Node != "y" {
		t.Fatalf("bodySteps = %+v", got)
	}
	got = bodySteps([]ast.Require{{Field: "a"}}, []ast.Exec{{Node: "x"}})
	if len(got) != 2 || got[0].Require == nil || got[1].Exec == nil {
		t.Fatalf("no lines: requires first, got %+v", got)
	}
}
