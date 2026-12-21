//ff:func feature=tangdown type=util control=sequence
//ff:what TestApplyFixupsUnknown — run/checking fixups naming an undeclared node Edge Id are errors
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestApplyFixupsUnknown: a deferred `run` or `checking` target whose Edge Id
// no node declared fails instead of filling an empty name.
func TestApplyFixupsUnknown(t *testing.T) {
	d := newDec(testWire)
	d.ast.Cases = []ast.Case{{Execs: []ast.Exec{{}}, Nodes: []ast.Node{{}}}}
	d.execCaseFixups = []nameFixup{{tid: 42}}
	if err := applyExecFixups(d); err == nil {
		t.Error("exec fixup: want error")
	}
	d.checkFixups = []nameFixup{{tid: 42}}
	if err := applyCheckFixups(d); err == nil {
		t.Error("check fixup: want error")
	}
}
