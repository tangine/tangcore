//ff:func feature=tangdown type=util control=sequence
//ff:what TestEmitAttackForce — explicit force sets F_FORCE + value on the wire, omitted force leaves it off, out-of-range force errors
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitAttackForce encodes an explicit-force attack and decodes the LINK
// back: F_FORCE must be set and carry 0.5. The omitted form must decode with
// no F_FORCE and no Force. A force VFix cannot represent (1.5) is a hard error.
func TestEmitAttackForce(t *testing.T) {
	e := testEnc(&tidTable{nodeByCase: map[string]tangine.TID{nodeKey(0, "a"): 7, nodeKey(0, "b"): 8}})
	ref := doc.StmtRef{Sec: 5, Path: []int{0, 2, 0}}
	decode := func(words []core.Word) tangine.EdgePacket {
		t.Helper()
		rec, _, err := core.DecodeRecord(words)
		if err != nil {
			t.Fatalf("DecodeRecord: %v", err)
		}
		ep, err := tangine.DecodeEdge(rec, testWire)
		if err != nil {
			t.Fatalf("DecodeEdge: %v", err)
		}
		return ep
	}
	half := 0.5
	words, err := emitAttack(e, ref, ast.Attack{Attacker: "a", Target: "b", Force: &half}, tangine.Span{})
	if err != nil {
		t.Fatalf("emitAttack(0.5): %v", err)
	}
	ep := decode(words)
	if ep.Flags&tangine.EdgeFlagForce == 0 || ep.Force == nil || ep.Force.Float() != 0.5 || ep.Src != 7 || ep.DstTID != 8 {
		t.Fatalf("explicit force decoded as %+v", ep)
	}
	words, err = emitAttack(e, ref, ast.Attack{Attacker: "a", Target: "b"}, tangine.Span{})
	if err != nil {
		t.Fatalf("emitAttack(omitted): %v", err)
	}
	if ep := decode(words); ep.Flags&tangine.EdgeFlagForce != 0 || ep.Force != nil {
		t.Fatalf("omitted force decoded as %+v", ep)
	}
	big := 1.5
	if _, err := emitAttack(e, ref, ast.Attack{Attacker: "a", Target: "b", Force: &big}, tangine.Span{}); err == nil {
		t.Fatal("force 1.5 must be a hard error")
	}
}
