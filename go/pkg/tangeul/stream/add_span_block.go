//ff:func feature=tangdown type=util control=sequence
//ff:what addSpanBlock — record a PROSE span as a SectionBlock heading (pending SECTION) or a ProseBlock
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// addSpanBlock appends the Block a PROSE record describes: the heading of the
// pending SECTION (clearing it) or a free-standing ProseBlock.
func addSpanBlock(d *dec, pendingSection *int, ws tangine.Span) error {
	span, err := fromWireSpan(ws)
	if err != nil {
		return err
	}
	if *pendingSection >= 0 {
		d.blocks = append(d.blocks, doc.Block{Kind: doc.SectionBlock, Span: span, Ref: doc.StmtRef{Sec: tangine.SectionCode(*pendingSection)}})
		*pendingSection = -1
		return nil
	}
	d.blocks = append(d.blocks, doc.Block{Kind: doc.ProseBlock, Span: span})
	return nil
}
