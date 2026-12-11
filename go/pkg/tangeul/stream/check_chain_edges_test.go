//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestCheckChainEdges — the canonical expansion passes; wrong prop, src or dst fails
package stream

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
)

// TestCheckChainEdges checks a three-node expansion and its three corruptions.
func TestCheckChainEdges(t *testing.T) {
	sup := toulmin.PropSupersedes
	tids := []toulmin.TID{1, 2, 3}
	good := []toulmin.EdgePacket{{Prop: sup, Src: 1, DstTID: 2}, {Prop: sup, Src: 1, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}
	rows := []struct {
		name    string
		last    toulmin.EdgePacket
		wantErr bool
	}{
		{"canonical", good[2], false},
		{"wrong prop", toulmin.EdgePacket{Prop: toulmin.PropAttacks, Src: 2, DstTID: 3}, true},
		{"wrong src", toulmin.EdgePacket{Prop: sup, Src: 1, DstTID: 3}, true},
		{"wrong dst", toulmin.EdgePacket{Prop: sup, Src: 2, DstTID: 1}, true},
	}
	for _, r := range rows {
		rel := []toulmin.EdgePacket{good[0], good[1], r.last}
		if err := checkChainEdges(rel, tids); (err != nil) != r.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", r.name, err, r.wantErr)
		}
	}
}
