//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildAttack — an ATTACKS LINK rebuilds attacker/target names, F_FORCE becomes an explicit Force, no F_FORCE stays nil
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestBuildAttack covers the outside-a-case error, the omitted-force and
// explicit-force forms, and a forward attack whose names arrive later.
func TestBuildAttack(t *testing.T) {
	if _, err := buildAttack(newDec(testWire), tangine.EdgePacket{Prop: tangine.PropAttacks}); err == nil {
		t.Fatal("outside a case: want error")
	}
	d := newDec(testWire)
	d.curCase = 0
	d.ast.Cases = []ast.Case{{}}
	d.nodeName[7], d.nodeName[8] = "block ip", "authenticate"
	if _, err := buildAttack(d, tangine.EdgePacket{Prop: tangine.PropAttacks, Src: 7, DstTID: 8}); err != nil {
		t.Fatal(err)
	}
	if a := d.ast.Cases[0].Attacks[0]; a.Attacker != "block ip" || a.Target != "authenticate" || a.Force != nil {
		t.Fatalf("omitted: got %+v", a)
	}
	one := tangine.VFix(10000)
	ref, err := buildAttack(d, tangine.EdgePacket{Prop: tangine.PropAttacks, Src: 9, DstTID: 8, Flags: tangine.EdgeFlagForce, Force: &one})
	if err != nil || ref.Path[2] != 1 {
		t.Fatalf("explicit: ref %+v, err %v", ref, err)
	}
	d.nodeName[9] = "later"
	if err := applyLateNames(d); err != nil {
		t.Fatal(err)
	}
	if a := d.ast.Cases[0].Attacks[1]; a.Force == nil || *a.Force != 1 || a.Attacker != "later" {
		t.Fatalf("explicit 1 must stay explicit, forward name filled: got %+v", a)
	}
}
