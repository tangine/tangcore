//ff:func feature=tangdown type=util control=sequence
//ff:what addText — append a TEXT record carrying s to the statement prefix and return its Edge Id
package stream

import (
	"github.com/geul-org/gogeul/pkg/core"
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// addText issues the next Edge Id, appends a TEXT record carrying s to the
// statement prefix, and returns the Edge Id that label/means/with references
// point at. The id is written in the record, so the reader resolves it directly.
// An encoding error is recorded on e (setErr); the id is still returned.
func addText(e *enc, prefix *[]core.Word, s string) tangine.TID {
	id := issueID(e)
	ws, err := tangine.EncodeText(tangine.TextPacket{TID: id, Bytes: []byte(s)}, e.wire)
	setErr(e, err)
	*prefix = append(*prefix, ws...)
	return id
}
