//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestRegisterFuncNodes — records alias/name per Func node TID, zero and non-zero alias, empty input
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestRegisterFuncNodes drives registerFuncNodes directly (white-box) over the
// loop's zero-iteration case (no Func nodes: d.funcRef stays empty) and its
// nonzero-iteration case covering both the fn.Func == nil branch (alias stays
// 0, a local reference) and the fn.Func != nil branch (alias is read from the
// F_FUNC slot), plus a TID with no recorded label (firstLabel's empty-string
// path).
func TestRegisterFuncNodes(t *testing.T) {
	tests := []struct {
		name      string
		funcNodes []tangine.NodePacket
		labels    map[tangine.TID][]string
		want      map[tangine.TID]funcInfo
	}{
		{
			name:      "no func nodes",
			funcNodes: nil,
			labels:    map[tangine.TID][]string{1: {"withdraw"}},
			want:      map[tangine.TID]funcInfo{},
		},
		{
			name: "nil Func slot and labeled node",
			funcNodes: []tangine.NodePacket{
				{TID: 5, Func: nil},
			},
			labels: map[tangine.TID][]string{5: {"withdraw", "extra"}},
			want: map[tangine.TID]funcInfo{
				5: {alias: 0, name: "withdraw"},
			},
		},
		{
			name: "non-nil Func slot with alias",
			funcNodes: []tangine.NodePacket{
				{TID: 7, Func: &tangine.FuncRef{Alias: 3}},
			},
			labels: map[tangine.TID][]string{7: {"log"}},
			want: map[tangine.TID]funcInfo{
				7: {alias: 3, name: "log"},
			},
		},
		{
			name: "unlabeled TID falls back to empty name",
			funcNodes: []tangine.NodePacket{
				{TID: 9, Func: &tangine.FuncRef{Alias: 2}},
			},
			labels: map[tangine.TID][]string{},
			want: map[tangine.TID]funcInfo{
				9: {alias: 2, name: ""},
			},
		},
		{
			name: "multiple func nodes in one statement",
			funcNodes: []tangine.NodePacket{
				{TID: 10, Func: nil},
				{TID: 11, Func: &tangine.FuncRef{Alias: 4}},
			},
			labels: map[tangine.TID][]string{10: {"a"}, 11: {"b"}},
			want: map[tangine.TID]funcInfo{
				10: {alias: 0, name: "a"},
				11: {alias: 4, name: "b"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDec(testWire)
			registerFuncNodes(d, tt.funcNodes, tt.labels)
			if !reflect.DeepEqual(d.funcRef, tt.want) {
				t.Errorf("funcRef = %+v, want %+v", d.funcRef, tt.want)
			}
		})
	}
}
