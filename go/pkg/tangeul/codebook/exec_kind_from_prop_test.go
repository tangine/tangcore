//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestExecKindFromProp — do/undo/run map to exec kinds; any other relation fails
package codebook

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestExecKindFromProp(t *testing.T) {
	want := map[tangine.PropCode]ast.ExecKind{tangine.PropDo: ast.DoExec, tangine.PropUndo: ast.UndoExec, tangine.PropRun: ast.RunExec}
	for p, k := range want {
		if got, err := ExecKindFromProp(p); err != nil || got != k {
			t.Fatalf("0x%04X: %v %v", uint16(p), got, err)
		}
	}
	if _, err := ExecKindFromProp(tangine.PropAttacks); err == nil {
		t.Fatal("attacks: want error")
	}
}
