//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestBuildSupersedeChain — a full expansion rebuilds the chain; malformed runs are errors
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestBuildSupersedeChain rebuilds a three-name chain into the open case and
// rejects a non-triangular edge count, a run outside a case, and runs that are
// not the canonical expansion. A node not yet read is filled by applyLateNames.
func TestBuildSupersedeChain(t *testing.T) {
	sup := tangine.PropSupersedes
	good := []tangine.EdgePacket{{Prop: sup, Src: 1, DstTID: 2}, {Prop: sup, Src: 1, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}
	rows := []struct {
		name    string
		curCase int
		rel     []tangine.EdgePacket
		wantErr bool
	}{
		{"chain", 0, good, false},
		{"two edges", 0, good[:2], true},
		{"not supersedes", 0, []tangine.EdgePacket{{Prop: tangine.PropAttacks}, {}, {}}, true},
		{"outside case", -1, good, true},
		{"wrong pair", 0, []tangine.EdgePacket{good[0], good[1], {Prop: sup, Src: 3, DstTID: 2}}, true},
		{"later non-supersede", 0, []tangine.EdgePacket{good[0], good[1], {Prop: tangine.PropAttacks, Src: 2, DstTID: 3}}, true},
	}
	for _, r := range rows {
		d := newDec(testWire)
		d.ast.Cases = []ast.Case{{Name: "c", Supersedes: []ast.Supersede{{Superseder: "x", Superseded: "y"}}}}
		d.curCase = r.curCase
		d.nodeName[1], d.nodeName[2] = "a", "b"
		ref, err := buildSupersedeChain(d, r.rel)
		if r.wantErr && err == nil {
			t.Errorf("%s: want error", r.name)
		}
		if r.wantErr {
			continue
		}
		d.nodeName[3] = "c"
		if err == nil {
			err = applyLateNames(d)
		}
		if err != nil {
			t.Fatalf("%s: %v", r.name, err)
		}
		if !reflect.DeepEqual(ref.Path, []int{0, 4, 1}) {
			t.Errorf("%s: ref = %+v, want path [0 4 1]", r.name, ref)
		}
		if got, want := d.ast.Cases[0].Supersedes[1:], expandChain([]string{"a", "b", "c"}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: supersedes = %+v, want %+v", r.name, got, want)
		}
	}
}
