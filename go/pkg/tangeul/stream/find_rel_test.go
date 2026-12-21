//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestFindRel — an empty slice, a matching predicate, and no match after a full scan
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestFindRel covers findRel's loop with zero iterations, a match found
// partway through, and a full scan that finds nothing.
func TestFindRel(t *testing.T) {
	cases := []struct {
		name   string
		rel    []tangine.EdgePacket
		prop   tangine.PropCode
		want   tangine.EdgePacket
		wantOK bool
	}{
		{name: "empty", rel: nil, prop: tangine.PropDo, wantOK: false},
		{
			name: "matchSecond",
			rel: []tangine.EdgePacket{
				{Prop: tangine.PropRequires},
				{Prop: tangine.PropDo, Src: 3},
			},
			prop:   tangine.PropDo,
			want:   tangine.EdgePacket{Prop: tangine.PropDo, Src: 3},
			wantOK: true,
		},
		{
			name: "noMatch",
			rel: []tangine.EdgePacket{
				{Prop: tangine.PropRequires},
				{Prop: tangine.PropUndo},
			},
			prop:   tangine.PropDo,
			wantOK: false,
		},
	}
	for _, c := range cases {
		got, ok := findRel(c.rel, c.prop)
		if ok != c.wantOK {
			t.Errorf("%s: ok = %v, want %v", c.name, ok, c.wantOK)
		}
		if ok && got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
