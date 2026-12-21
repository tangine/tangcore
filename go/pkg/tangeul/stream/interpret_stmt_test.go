//ff:func feature=tangdown type=util control=sequence
//ff:what TestInterpretStmt — decodeBody/assignPrefix/buildLabelMap errors, node- and edge-shaped statements, and the multi-primary error
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestInterpretStmt exercises every branch of interpretStmt: the decodeBody,
// assignPrefix and buildLabelMap error propagations, the len(primaries)==1
// node-shaped path (success and a buildFromNode failure), the
// len(primaries)==0 edge-shaped path (success and a buildFromEdge failure),
// and the final more-than-one-primary hard error.
func TestInterpretStmt(t *testing.T) {
	span := tangine.Span{Off: 0, Len: 4}

	t.Run("decodeBodyError", func(t *testing.T) {
		if _, err := interpretStmt(newDec(testWire), nil, nil); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("singlePrimarySuccess", func(t *testing.T) {
		d := newDec(testWire)
		d.texts[1] = "acct"
		d.texts[2] = "bank"
		body := []rawPacket{
			isNodeRaw(t, tangine.NodePacket{TID: 5, Type: tangine.NodeNamespace, Span: span}),
			isEdgeRaw(t, tangine.EdgePacket{Prop: tangine.PropLabel, Src: 5, DstTID: 1, Span: span}),
			isEdgeRaw(t, tangine.EdgePacket{Prop: tangine.PropLabel, Src: 5, DstTID: 2, Span: span}),
		}
		blk, err := interpretStmt(d, nil, body)
		if err != nil {
			t.Fatalf("interpretStmt: %v", err)
		}
		if blk.Kind != doc.StmtBlock || blk.Ref.Sec != tangine.SectionSubject {
			t.Errorf("got %+v, want a Subject StmtBlock", blk)
		}
		if d.ast.Subject != "acct" || d.ast.Package != "bank" {
			t.Errorf("Subject = %q of %q, want acct of bank", d.ast.Subject, d.ast.Package)
		}
	})
	t.Run("singlePrimaryBuildFromNodeError", func(t *testing.T) {
		body := []rawPacket{isNodeRaw(t, tangine.NodePacket{TID: 5, Type: tangine.NodeGroup, Span: span})}
		if _, err := interpretStmt(newDec(testWire), nil, body); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("zeroPrimaryBuildFromEdgeSuccess", func(t *testing.T) {
		d := newDec(testWire)
		d.curCase = 0
		d.ast.Cases = []ast.Case{{}}
		body := []rawPacket{isEdgeRaw(t, tangine.EdgePacket{Prop: tangine.PropAttacks, Src: 1, DstTID: 2, Span: span})}
		blk, err := interpretStmt(d, nil, body)
		if err != nil {
			t.Fatalf("interpretStmt: %v", err)
		}
		if blk.Kind != doc.StmtBlock || blk.Ref.Sec != tangine.SectionCases {
			t.Errorf("got %+v, want a Cases StmtBlock", blk)
		}
		if len(d.ast.Cases[0].Attacks) != 1 {
			t.Errorf("Attacks = %d, want 1", len(d.ast.Cases[0].Attacks))
		}
	})
	t.Run("zeroPrimaryBuildFromEdgeError", func(t *testing.T) {
		d := newDec(testWire)
		d.texts[2] = "label"
		// Only a label edge: primaries is empty and rel (after splitEdges) is
		// empty too, so buildFromEdge's own arity check fails.
		body := []rawPacket{isEdgeRaw(t, tangine.EdgePacket{Prop: tangine.PropLabel, Src: 1, DstTID: 2, Span: span})}
		if _, err := interpretStmt(d, nil, body); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("multiPrimaryError", func(t *testing.T) {
		body := []rawPacket{
			isNodeRaw(t, tangine.NodePacket{TID: 1, Type: tangine.NodeNamespace, Span: span}),
			isNodeRaw(t, tangine.NodePacket{TID: 2, Type: tangine.NodeNamespace, Span: span}),
		}
		if _, err := interpretStmt(newDec(testWire), nil, body); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("assignPrefixError", func(t *testing.T) {
		d := newDec(testWire)
		body := []rawPacket{isNodeRaw(t, tangine.NodePacket{TID: 1, Type: tangine.NodeRule, Span: span})}
		badText := rawPacket{Class: classPayload, Rec: core.Record{Kind: core.KindEdge, Codec: core.CodecIssuer1Word, Issuer: []core.Word{0}, Format: tangine.FormatText}}
		if _, err := interpretStmt(d, []rawPacket{badText}, body); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("buildLabelMapError", func(t *testing.T) {
		body := []rawPacket{
			isNodeRaw(t, tangine.NodePacket{TID: 1, Type: tangine.NodeNamespace, Span: span}),
			isEdgeRaw(t, tangine.EdgePacket{Prop: tangine.PropLabel, Src: 1, DstTID: 99, Span: span}),
		}
		if _, err := interpretStmt(newDec(testWire), nil, body); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})

	wd := newDec(tangine.Wire{Span: 4})
	wide, _ := tangine.EncodeNode(tangine.NodePacket{TID: 8, Type: tangine.NodeNamespace, Span: tangine.Span{Off: 1 << 32}}, wd.wire)
	if _, err := interpretStmt(wd, nil, []rawPacket{rawOf(t, wide)}); err == nil {
		t.Fatal("span past 32 bits: want error")
	}
}
