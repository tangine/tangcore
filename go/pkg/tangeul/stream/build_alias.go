//ff:func feature=tango type=util control=sequence
//ff:what buildAlias — append a See alias, resolving its package path from the importedFrom edge
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildAlias appends the ast.See an Alias node declares: its name is the label
// and its package path is the Text the importedFrom edge points at.
func buildAlias(d *dec, name string, rel []toulmin.EdgePacket) (doc.StmtRef, error) {
	see := ast.See{Alias: name}
	if e, ok := findRel(rel, toulmin.PropImportedFrom); ok {
		pkg, known := d.texts[toulmin.TID(e.DstTID)]
		if !known {
			return doc.StmtRef{}, fmt.Errorf("tangeul/stream: see %q package references unknown Text %d", name, e.DstTID)
		}
		see.Package = pkg
	}
	idx := len(d.ast.Sees)
	d.ast.Sees = append(d.ast.Sees, see)
	return doc.StmtRef{Sec: toulmin.SectionSee, Path: []int{idx}}, nil
}
