//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestBuildAlias — buildAlias resolves the package path from importedFrom, or leaves it empty without one
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestBuildAlias checks buildAlias appends an ast.See named after the label,
// with its Package resolved from the importedFrom edge's Text when present, and
// left empty when the edge is absent.
func TestBuildAlias(t *testing.T) {
	cases := []struct {
		name    string
		rel     []tangine.EdgePacket
		texts   map[tangine.TID]string
		wantPkg string
	}{
		{
			name:    "with importedFrom edge",
			rel:     []tangine.EdgePacket{{Prop: tangine.PropImportedFrom, DstTID: 5}},
			texts:   map[tangine.TID]string{5: "bank/pkg"},
			wantPkg: "bank/pkg",
		},
		{
			name:    "without importedFrom edge",
			rel:     nil,
			texts:   map[tangine.TID]string{},
			wantPkg: "",
		},
	}
	for _, c := range cases {
		d := newDec(testWire)
		d.texts = c.texts
		ref, err := buildAlias(d, "bank", c.rel)
		if err != nil {
			t.Fatalf("%s: buildAlias: %v", c.name, err)
		}
		if len(d.ast.Sees) != 1 {
			t.Fatalf("%s: Sees len = %d, want 1", c.name, len(d.ast.Sees))
		}
		got := d.ast.Sees[0]
		if got.Alias != "bank" || got.Package != c.wantPkg {
			t.Errorf("%s: See = %+v, want Alias=bank Package=%q", c.name, got, c.wantPkg)
		}
		if ref.Sec != tangine.SectionSee || len(ref.Path) != 1 || ref.Path[0] != 0 {
			t.Errorf("%s: StmtRef = %+v", c.name, ref)
		}
	}
}
