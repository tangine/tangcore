//ff:func feature=tango type=util control=sequence
//ff:what proseWords — encode a PROSE record for a source span
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// proseWords encodes a PROSE record carrying s. It backs both standalone prose
// blocks and the heading span that follows a SECTION.
func proseWords(e *enc, s doc.Span) []core.Word {
	ws := toWireSpan(s)
	return controlWords(e, toulmin.ControlProse, 0, &ws)
}
