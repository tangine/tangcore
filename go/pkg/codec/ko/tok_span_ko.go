//ff:func feature=tango type=parser control=sequence
//ff:what tokSpanKo — the source span of a token of an item's text
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// tokSpanKo returns the span of t, a token of it.Text (tokenizeKo: Off and
// End are byte offsets in it.Text), in source columns: it.Text starts at
// it.Col. A name token covers its backtick chain only, not a particle after it.
func tokSpanKo(it scan.Item, t tokKo) ast.Span {
	return spanKo(it.No, it.Col+t.Off, it.Col+t.End)
}
