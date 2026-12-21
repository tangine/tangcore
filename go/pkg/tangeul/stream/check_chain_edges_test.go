//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestCheckChainEdges — the canonical expansion passes; wrong prop, src or dst fails
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestCheckChainEdges checks a three-node expansion and its three corruptions.
func TestCheckChainEdges(t *testing.T) {
	sup := tangine.PropSupersedes
	tids := []tangine.TID{1, 2, 3}
	good := []tangine.EdgePacket{{Prop: sup, Src: 1, DstTID: 2}, {Prop: sup, Src: 1, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}
	rows := []struct {
		name    string
		last    tangine.EdgePacket
		wantErr bool
	}{
		{"canonical", good[2], false},
		{"wrong prop", tangine.EdgePacket{Prop: tangine.PropAttacks, Src: 2, DstTID: 3}, true},
		{"wrong src", tangine.EdgePacket{Prop: sup, Src: 1, DstTID: 3}, true},
		{"wrong dst", tangine.EdgePacket{Prop: sup, Src: 2, DstTID: 1}, true},
	}
	for _, r := range rows {
		rel := []tangine.EdgePacket{good[0], good[1], r.last}
		if err := checkChainEdges(rel, tids); (err != nil) != r.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", r.name, err, r.wantErr)
		}
	}
}
