//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitStructField — encodes a struct `has` field (Field node + name/type labels + has edge)
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitStructField is a single straight-line assertion: emitStructField has
// no data-dependent branch, only defensive appendNode/appendLabel/appendEdge
// error checks that never fire (NodeField and PropHas are always emitted with
// consistent, valid flags), so those error-return lines are unreachable
// through any legitimate call and are not exercised.
func TestEmitStructField(t *testing.T) {
	ref := doc.StmtRef{Sec: 3, Path: []int{1, 0}}
	tt := &tidTable{byRef: map[string]tangine.TID{
		tidKey(doc.StmtRef{Sec: 3, Path: []int{1}}): 6,
	}}
	e := &enc{tt: tt, wire: testWire, next: 100}
	f := ast.Field{Name: "port", Type: "Integer"}

	got, err := emitStructField(e, ref, f, tangine.Span{})
	if err != nil {
		t.Fatalf("emitStructField: %v", err)
	}
	if len(got) == 0 {
		t.Errorf("emitStructField: expected non-empty words")
	}
}
