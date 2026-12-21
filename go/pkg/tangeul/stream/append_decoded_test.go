//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestAppendDecoded — NODE and LINK records decode into their lists; bad, repeated-id and span-less records fail
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// TestAppendDecoded decodes a NODE and a LINK, then checks malformed records, an
// Edge Id seen twice, and a payload-class record.
func TestAppendDecoded(t *testing.T) {
	nw, _ := tangine.EncodeNode(tangine.NodePacket{TID: 1, Type: tangine.NodeCase, Span: tangine.Span{Off: 2, Len: 3}}, testWire)
	ew, _ := tangine.EncodeEdge(tangine.EdgePacket{ID: 2, Prop: tangine.PropAttacks, Span: tangine.Span{Off: 5, Len: 6}}, testWire)
	d := newDec(testWire)
	var nodes []tangine.NodePacket
	var edges []tangine.EdgePacket
	if s, err := appendDecoded(d, &nodes, &edges, rawOf(t, nw)); err != nil || s.Off != 2 || len(nodes) != 1 {
		t.Fatalf("node: %+v %v", s, err)
	}
	if s, err := appendDecoded(d, &nodes, &edges, rawOf(t, ew)); err != nil || s.Off != 5 || len(edges) != 1 {
		t.Fatalf("edge: %+v %v", s, err)
	}
	bad := []rawPacket{
		rawOf(t, nw),
		rawOf(t, ew),
		{Class: classNode, Rec: core.Record{Kind: core.KindEdge, Codec: tangine.CodecCaseDeclare}},
		{Class: classLink, Rec: core.Record{Kind: core.KindEdge, Codec: tangine.CodecAttacks}},
		{Class: classPayload},
	}
	for i, rp := range bad {
		if _, err := appendDecoded(d, &nodes, &edges, rp); err == nil {
			t.Fatalf("bad %d: want error", i)
		}
	}
}
