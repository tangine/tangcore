//ff:func feature=tangdown type=util control=selection
//ff:what spanOfRaw — the SPAN of a NODE or LINK record (decoded at the document widths)
package stream

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// spanOfRaw decodes rp just far enough to return its SPAN; only NODE and LINK
// records carry one.
func spanOfRaw(d *dec, rp rawPacket) (tangine.Span, error) {
	switch rp.Class {
	case classNode:
		p, err := tangine.DecodeNode(rp.Rec, d.wire)
		return p.Span, err
	case classLink:
		p, err := tangine.DecodeEdge(rp.Rec, d.wire)
		return p.Span, err
	default:
		return tangine.Span{}, errors.New("tangeul/stream: spanOfRaw on a span-less record")
	}
}
