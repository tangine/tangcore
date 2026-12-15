//ff:func feature=tango type=codegen control=sequence
//ff:what TestJudgesCase — requires and unconditional dos judge nothing; a conditional do judges its case

//go:build ignore

package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestJudgesCase(t *testing.T) {
	steps := orderBodySteps([]ast.Require{{Field: "f", Line: 1}}, []ast.Exec{{Kind: ast.DoExec, Line: 2}})
	if judgesCase(steps) {
		t.Error("require + unconditional do: want false")
	}
	steps = append(steps, bodyStep{Exec: &ast.Exec{Kind: ast.DoExec, Node: "c"}})
	if !judgesCase(steps) {
		t.Error("conditional do: want true")
	}
}
