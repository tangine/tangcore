//ff:func feature=tangdown type=util control=sequence
//ff:what controlWords — issue an Edge Id and encode a SECTION / CASE-BEGIN / CASE-END / PROSE record
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// controlWords encodes a framing record with a fresh Edge Id: CASE-BEGIN /
// CASE-END carry the case Edge Id in arg, SECTION a section code, PROSE a span.
// An encoding error is recorded on e (setErr) and no words are returned.
func controlWords(e *enc, code tangine.ControlCode, arg uint64, span *tangine.Span) []core.Word {
	ws, err := tangine.EncodeControl(tangine.ControlPacket{ID: issueID(e), Code: code, Arg: arg, Span: span}, e.wire)
	setErr(e, err)
	return ws
}
