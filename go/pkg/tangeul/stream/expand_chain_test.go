//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestExpandChain — canonical i<j pair order with Chain only on the first edge
package stream

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestExpandChain checks the expansion of chains of 0, 1, 3 and 4 names.
func TestExpandChain(t *testing.T) {
	rows := []struct {
		names []string
		want  []ast.Supersede
	}{
		{nil, nil},
		{[]string{"a"}, nil},
		{[]string{"a", "b", "c"}, []ast.Supersede{
			{Superseder: "a", Superseded: "b", Chain: []string{"a", "b", "c"}},
			{Superseder: "a", Superseded: "c"},
			{Superseder: "b", Superseded: "c"},
		}},
		{[]string{"a", "b", "c", "d"}, []ast.Supersede{
			{Superseder: "a", Superseded: "b", Chain: []string{"a", "b", "c", "d"}},
			{Superseder: "a", Superseded: "c"}, {Superseder: "a", Superseded: "d"},
			{Superseder: "b", Superseded: "c"}, {Superseder: "b", Superseded: "d"},
			{Superseder: "c", Superseded: "d"},
		}},
	}
	for _, r := range rows {
		if got := expandChain(r.names); !reflect.DeepEqual(got, r.want) {
			t.Errorf("expandChain(%v) = %+v, want %+v", r.names, got, r.want)
		}
	}
}
