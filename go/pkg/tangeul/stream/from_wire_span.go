//ff:func feature=tangdown type=util control=sequence
//ff:what fromWireSpan — narrow a wire tangine.Span to a logical doc.Span, rejecting values past 32 bits
package stream

import (
	"errors"
	"math"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// fromWireSpan converts a wire tangine.Span back to a logical doc.Span. doc.Span is
// 32-bit, so an offset or length beyond that is reported instead of truncated.
func fromWireSpan(s tangine.Span) (doc.Span, error) {
	if s.Off > math.MaxUint32 || s.Len > math.MaxUint32 {
		return doc.Span{}, errors.New("tangeul/stream: span exceeds 32-bit source offsets")
	}
	return doc.Span{Off: uint32(s.Off), Len: uint32(s.Len)}, nil
}
