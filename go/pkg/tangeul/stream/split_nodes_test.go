//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestSplitNodes — Func nodes and primary nodes partition correctly, including the empty and single-kind cases
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestSplitNodes drives splitNodes over an empty slice (the loop runs zero
// times), an all-Func slice, an all-primary slice and a mixed slice, checking
// that every Type==tangine.NodeFunc node lands in funcNodes (in order) and
// every other node lands in primaries (in order).
func TestSplitNodes(t *testing.T) {
	fn1 := tangine.NodePacket{TID: 1, Type: tangine.NodeFunc}
	fn2 := tangine.NodePacket{TID: 2, Type: tangine.NodeFunc}
	rule := tangine.NodePacket{TID: 3, Type: tangine.NodeRule}
	kase := tangine.NodePacket{TID: 4, Type: tangine.NodeCase}

	cases := []struct {
		name          string
		nodes         []tangine.NodePacket
		wantFuncNodes []tangine.NodePacket
		wantPrimaries []tangine.NodePacket
	}{
		{name: "empty", nodes: nil, wantFuncNodes: nil, wantPrimaries: nil},
		{name: "all func", nodes: []tangine.NodePacket{fn1, fn2}, wantFuncNodes: []tangine.NodePacket{fn1, fn2}, wantPrimaries: nil},
		{name: "all primary", nodes: []tangine.NodePacket{rule, kase}, wantFuncNodes: nil, wantPrimaries: []tangine.NodePacket{rule, kase}},
		{name: "mixed", nodes: []tangine.NodePacket{rule, fn1, kase, fn2}, wantFuncNodes: []tangine.NodePacket{fn1, fn2}, wantPrimaries: []tangine.NodePacket{rule, kase}},
	}
	for _, c := range cases {
		gotFuncNodes, gotPrimaries := splitNodes(c.nodes)
		if !reflect.DeepEqual(gotFuncNodes, c.wantFuncNodes) {
			t.Errorf("%s: funcNodes = %+v, want %+v", c.name, gotFuncNodes, c.wantFuncNodes)
		}
		if !reflect.DeepEqual(gotPrimaries, c.wantPrimaries) {
			t.Errorf("%s: primaries = %+v, want %+v", c.name, gotPrimaries, c.wantPrimaries)
		}
	}
}
