//ff:func feature=tangdown type=util control=sequence
//ff:what toWireSpan — convert a logical doc.Span to a wire tangine.Span
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// toWireSpan converts a logical doc.Span (offset/length into Source) to a wire
// tangine.Span. The wire width is declared per document by the SOURCE record, so
// no width limit applies here; the record encoder rejects a span the declared
// width cannot hold.
func toWireSpan(s doc.Span) tangine.Span {
	return tangine.Span{Off: uint64(s.Off), Len: uint64(s.Len)}
}
