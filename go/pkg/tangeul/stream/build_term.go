//ff:func feature=tangdown type=util control=sequence
//ff:what buildTerm — append a Definitions term (DefKind from role, value and spec ref from edges)
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildTerm appends the ast.Definition a Term node declares: its DefKind from the
// role bits, a const's literal value from the means edge, and an `as` spec
// reference from the sameAs edge (resolved through its Func node).
func buildTerm(d *dec, tid tangine.TID, name string, role tangine.RoleCode, rel []tangine.EdgePacket) (doc.StmtRef, error) {
	def := ast.Definition{Name: name, Kind: ast.DefKind(role)}
	if e, ok := findRel(rel, tangine.PropMeans); ok {
		value, known := d.texts[e.DstTID]
		if !known {
			return doc.StmtRef{}, fmt.Errorf("tangeul/stream: definition %q value references unknown Text %d", name, e.DstTID)
		}
		if err := applyTermValue(&def, value); err != nil {
			return doc.StmtRef{}, err
		}
	}
	sp, err := termSpecRef(d, rel)
	if err != nil {
		return doc.StmtRef{}, err
	}
	def.SpecRef = sp
	idx := len(d.ast.Defs)
	d.ast.Defs = append(d.ast.Defs, def)
	d.defByTID[tid] = idx
	return doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{idx}}, nil
}
