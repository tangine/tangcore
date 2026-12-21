//ff:func feature=tangdown type=util control=sequence
//ff:what decodePrefixItem — decode one statement-prefix TEXT record and register its Edge Id
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// decodePrefixItem decodes one prefix TEXT record, records its string under its
// Edge Id and registers that Id.
func decodePrefixItem(d *dec, rp rawPacket) error {
	tp, err := tangine.DecodeText(rp.Rec, d.wire)
	if err != nil {
		return err
	}
	d.texts[tp.TID] = string(tp.Bytes)
	return claimID(d, tp.TID)
}
