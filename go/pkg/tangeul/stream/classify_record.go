//ff:func feature=tangdown type=util control=selection
//ff:what classifyRecord — the reader class of a BODY record from its TOULMIN codec or GEUL format number
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// classifyRecord returns the reader class of r. A record outside the TANGEUL
// profile (another kind, another Issuer, an unassigned codec) is an error: the
// profile defines every BODY record. A PREDICATE-DECLARE record (the removed
// Rules condition rule) is outside the profile.
func classifyRecord(r core.Record) (recClass, error) {
	ref, err := tangine.RecordRef(r)
	if err != nil {
		return 0, err
	}
	_, _, _, isNode := tangine.NodeFromCodec(ref)
	_, _, isLink := tangine.PropFromCodec(ref)
	_, isControl := tangine.ControlFromFormat(ref.Format)
	switch {
	case isNode:
		return classNode, nil
	case isLink:
		return classLink, nil
	case ref.Format == tangine.FormatText:
		return classPayload, nil
	case isControl:
		return classControl, nil
	case ref.Format == tangine.FormatSource:
		return classSource, nil
	default:
		return 0, fmt.Errorf("tangeul/stream: record 0x%02X/0x%04X is not in the TANGEUL profile", ref.Codec, ref.Format)
	}
}
