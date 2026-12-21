//ff:func feature=tangdown type=util control=sequence
//ff:what termSpecRef — resolve a const term's `as` spec reference from its sameAs edge
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// termSpecRef returns the `as <ref>` spec reference of a const definition, or nil
// when there is none. The sameAs edge points at a Func node that carries the full
// reference spelling.
func termSpecRef(d *dec, rel []tangine.EdgePacket) (*ast.Ref, error) {
	e, ok := findRel(rel, tangine.PropSameAs)
	if !ok {
		return nil, nil
	}
	ref, err := resolveFuncRef(d, tangine.TID(e.DstTID))
	if err != nil {
		return nil, err
	}
	return &ref, nil
}
