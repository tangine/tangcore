//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitSee — encodes a package alias reference (Alias node + name label + importedFrom edge)
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitSee is a single straight-line assertion: emitSee has no data-dependent
// branch, only defensive appendNode/appendLabel/appendEdge error checks that
// never fire (NodeAlias and PropImportedFrom are always emitted with
// consistent, valid flags), so those error-return lines are unreachable
// through any legitimate call and are not exercised.
func TestEmitSee(t *testing.T) {
	ref := doc.StmtRef{Sec: 2, Path: []int{0}}
	e := &enc{tt: &tidTable{byRef: map[string]tangine.TID{}}, wire: testWire, next: 100}
	see := ast.See{Alias: "bank", Package: "bank/core"}

	got, err := emitSee(e, ref, see, tangine.Span{})
	if err != nil {
		t.Fatalf("emitSee: %v", err)
	}
	if len(got) == 0 {
		t.Errorf("emitSee: expected non-empty words")
	}
}
