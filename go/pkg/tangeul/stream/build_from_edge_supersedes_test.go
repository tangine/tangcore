//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildFromEdge_Supersedes — buildFromEdge routes PropSupersedes into a case, or errors outside one; several edges are a chain
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBuildFromEdge_Supersedes(t *testing.T) {
	t.Run("supersedes outside any case", func(t *testing.T) {
		if _, err := buildFromEdge(newDec(testWire), []tangine.EdgePacket{{Prop: tangine.PropSupersedes}}); err == nil {
			t.Fatalf("want error, got nil")
		}
	})

	t.Run("chain statement", func(t *testing.T) {
		d := newDec(testWire)
		d.curCase = 0
		d.ast.Cases = []ast.Case{{}}
		d.nodeName[1], d.nodeName[2], d.nodeName[3] = "a", "b", "c"
		sup := tangine.PropSupersedes
		rel := []tangine.EdgePacket{{Prop: sup, Src: 1, DstTID: 2}, {Prop: sup, Src: 1, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}
		if _, err := buildFromEdge(d, rel); err != nil {
			t.Fatalf("buildFromEdge(chain): %v", err)
		}
		if got := d.ast.Cases[0].Supersedes; len(got) != 3 || len(got[0].Chain) != 3 {
			t.Errorf("Supersedes = %+v, want a 3-edge chain", got)
		}
	})

	t.Run("supersedes inside a case", func(t *testing.T) {
		d := newDec(testWire)
		d.curCase = 0
		d.ast.Cases = []ast.Case{{}}
		d.nodeName[1] = "superseder"
		d.nodeName[2] = "superseded"
		ref, err := buildFromEdge(d, []tangine.EdgePacket{{Prop: tangine.PropSupersedes, Src: 1, DstTID: 2}})
		if err != nil {
			t.Fatalf("buildFromEdge: %v", err)
		}
		if len(d.ast.Cases[0].Supersedes) != 1 {
			t.Fatalf("Supersedes len = %d, want 1", len(d.ast.Cases[0].Supersedes))
		}
		s := d.ast.Cases[0].Supersedes[0]
		if s.Superseder != "superseder" || s.Superseded != "superseded" {
			t.Errorf("Supersede = %+v, want {superseder superseded}", s)
		}
		if ref.Sec != tangine.SectionCases || len(ref.Path) != 3 || ref.Path[1] != 4 {
			t.Errorf("StmtRef = %+v, want SectionCases path [0 4 0]", ref)
		}
	})
}
