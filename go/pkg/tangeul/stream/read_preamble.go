//ff:func feature=tangdown type=util control=sequence
//ff:what readPreamble — require the SOURCE record first in the BODY and read its text and SPAN width
package stream

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// readPreamble requires that the BODY opens with the SOURCE record (GEUL t002
// TOULMIN 문서) and returns its text with the SPAN width it declares for every
// later record.
func readPreamble(packets []rawPacket) (tangine.TextPacket, int, error) {
	if len(packets) == 0 || packets[0].Class != classSource {
		return tangine.TextPacket{}, 0, errors.New("tangeul/stream: BODY must open with the SOURCE record")
	}
	return tangine.DecodeSource(packets[0].Rec)
}
