//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildExecEdge — buildExecEdge covers its case guard, gate, do/undo FuncRef and run fixup paths
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestBuildExecEdge exercises every branch of buildExecEdge: the outside-case
// guard, an invalid ExecKindFromProp prop, an invalid gate operator, a do/undo
// edge missing its FuncRef dst, a do/undo edge whose Func node is unregistered,
// a successful do edge (with Once and a valid gate) resolving its Func, and a
// successful run edge deferring a case-name fixup.
func TestBuildExecEdge(t *testing.T) {
	// inCase builds a decoder state positioned inside an (empty) case 0.
	inCase := func() *dec {
		d := newDec(testWire)
		d.curCase = 0
		d.ast.Cases = []ast.Case{{}}
		return d
	}

	t.Run("outside any case", func(t *testing.T) {
		// newDec starts with curCase == -1.
		if _, err := buildExecEdge(newDec(testWire), tangine.EdgePacket{Prop: tangine.PropDo}); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("not an execution prop", func(t *testing.T) {
		if _, err := buildExecEdge(inCase(), tangine.EdgePacket{Prop: tangine.PropAttacks}); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("invalid gate op", func(t *testing.T) {
		e := tangine.EdgePacket{Prop: tangine.PropDo, Gate: &tangine.Gate{Op: tangine.GateOp(99), Percent: 50}}
		if _, err := buildExecEdge(inCase(), e); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("do missing FuncRef dst", func(t *testing.T) {
		if _, err := buildExecEdge(inCase(), tangine.EdgePacket{Prop: tangine.PropDo}); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("do unresolvable FuncRef", func(t *testing.T) {
		e := tangine.EdgePacket{Prop: tangine.PropDo, DstFunc: &tangine.FuncRef{Alias: 999}}
		if _, err := buildExecEdge(inCase(), e); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("do success with once and gate", func(t *testing.T) {
		d := inCase()
		d.nodeName[7] = "brewing complete"
		d.funcRef[5] = funcInfo{alias: 0, name: "serve"}
		e := tangine.EdgePacket{
			Prop:    tangine.PropDo,
			Src:     7,
			Flags:   tangine.EdgeFlagOnce,
			Gate:    &tangine.Gate{Op: tangine.GateAtLeast, Percent: 75},
			DstFunc: &tangine.FuncRef{Alias: 5},
		}
		ref, err := buildExecEdge(d, e)
		if err != nil {
			t.Fatalf("buildExecEdge: %v", err)
		}
		if len(d.ast.Cases[0].Execs) != 1 {
			t.Fatalf("Execs len = %d, want 1", len(d.ast.Cases[0].Execs))
		}
		x := d.ast.Cases[0].Execs[0]
		want := ast.Exec{
			Kind:      ast.DoExec,
			Node:      "brewing complete",
			Once:      true,
			Certainty: &ast.Certainty{Op: "at least", Percent: 75},
			Func:      &ast.Ref{Name: "serve"},
		}
		if !reflect.DeepEqual(x, want) {
			t.Errorf("Exec = %+v, want %+v", x, want)
		}
		wantRef := doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 3, 0}}
		if !reflect.DeepEqual(ref, wantRef) {
			t.Errorf("StmtRef = %+v, want %+v", ref, wantRef)
		}
	})

	t.Run("run success defers fixup", func(t *testing.T) {
		d := inCase()
		d.nodeName[7] = "brewing complete"
		ref, err := buildExecEdge(d, tangine.EdgePacket{Prop: tangine.PropRun, Src: 7, DstTID: 42})
		if err != nil {
			t.Fatalf("buildExecEdge: %v", err)
		}
		if len(d.ast.Cases[0].Execs) != 1 || d.ast.Cases[0].Execs[0].Kind != ast.RunExec {
			t.Fatalf("Execs = %+v, want one RunExec", d.ast.Cases[0].Execs)
		}
		wantFixup := []nameFixup{{caseIdx: 0, slotIdx: 0, tid: 42}}
		if !reflect.DeepEqual(d.execCaseFixups, wantFixup) {
			t.Errorf("execCaseFixups = %+v, want %+v", d.execCaseFixups, wantFixup)
		}
		wantRef := doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 3, 0}}
		if !reflect.DeepEqual(ref, wantRef) {
			t.Errorf("StmtRef = %+v, want %+v", ref, wantRef)
		}
	})
}
