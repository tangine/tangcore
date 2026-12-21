//ff:func feature=tangdown type=util control=sequence
//ff:what buildField — append a Field the node declares, routing by its has or requires edge
package stream

import (
	"errors"
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildField appends the Field a NodeField declares: a has edge makes it a struct
// definition field (owner = its term), a requires edge makes it a required field
// routed to its case or endpoint owner. The optional second label is the type.
func buildField(d *dec, tid tangine.TID, name string, labels map[tangine.TID][]string, rel []tangine.EdgePacket) (doc.StmtRef, error) {
	typ := ""
	if ls := labels[tid]; len(ls) > 1 {
		typ = ls[1]
	}
	if e, ok := findRel(rel, tangine.PropHas); ok {
		di, ok := d.defByTID[tangine.TID(e.Src)]
		if !ok {
			return doc.StmtRef{}, fmt.Errorf("tangeul/stream: field %q has-edge owner %d is not a declared definition", name, e.Src)
		}
		fi := len(d.ast.Defs[di].Fields)
		d.ast.Defs[di].Fields = append(d.ast.Defs[di].Fields, ast.Field{Name: name, Type: typ})
		return doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{di, fi}}, nil
	}
	if e, ok := findRel(rel, tangine.PropRequires); ok {
		return appendRequire(d, tangine.TID(e.Src), ast.Require{Field: name, Type: typ})
	}
	return doc.StmtRef{}, errors.New("tangeul/stream: field node has no has/requires link")
}
