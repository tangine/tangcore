//ff:func feature=tangdown type=util control=selection
//ff:what emitStmt — dispatch a StmtBlock to its section emitter
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// emitStmt routes a statement to the emitter for its section. Each emitter
// returns the statement's packets with all non-span payloads first and the
// span-bearing Node/Edge run second, so the reader groups by that shape.
func emitStmt(e *enc, ref doc.StmtRef, elem any, span tangine.Span) ([]core.Word, error) {
	switch ref.Sec {
	case tangine.SectionSubject:
		return emitSubject(e, ref, elem, span)
	case tangine.SectionSee:
		return emitSee(e, ref, elem, span)
	case tangine.SectionDefinitions:
		return emitDefinition(e, ref, elem, span)
	case tangine.SectionRules:
		return emitRule(e, ref, elem, span)
	case tangine.SectionCases:
		return emitCase(e, ref, elem, span)
	case tangine.SectionProvides:
		return emitProvides(e, ref, elem, span)
	case tangine.SectionInternal:
		return emitInternal(e, ref, elem, span)
	default:
		return nil, fmt.Errorf("tangeul/stream: unknown section %d", uint16(ref.Sec))
	}
}
