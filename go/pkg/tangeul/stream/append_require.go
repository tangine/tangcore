//ff:func feature=tangdown type=util control=selection
//ff:what appendRequire — route a required-field declaration to its case or endpoint owner
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// appendRequire appends r to the Requires slice of the owner identified by the
// requires-edge src TID — a Case or an Endpoint — and returns the matching
// StmtRef (slotKind 0). The owner's declared case or endpoint index routes the
// field without any section context, restoring the document order the split AST
// slices lose; an owner that is neither is an error.
func appendRequire(d *dec, owner tangine.TID, r ast.Require) (doc.StmtRef, error) {
	ci, isCase := d.caseByTID[owner]
	ei, isEndpoint := d.epByTID[owner]
	switch {
	case isCase:
		fi := len(d.ast.Cases[ci].Requires)
		d.ast.Cases[ci].Requires = append(d.ast.Cases[ci].Requires, r)
		return doc.StmtRef{Sec: tangine.SectionCases, Path: []int{ci, 0, fi}}, nil
	case isEndpoint:
		fi := len(d.ast.Provides[ei].Requires)
		d.ast.Provides[ei].Requires = append(d.ast.Provides[ei].Requires, r)
		return doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 0, fi}}, nil
	default:
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: requires edge owner %d is not a case or endpoint", owner)
	}
}
