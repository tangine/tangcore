//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what assignPrefix — record each prefix TEXT under its Edge Id
package stream

// assignPrefix decodes a statement's prefix records: each TEXT is recorded
// under its Edge Id.
func assignPrefix(d *dec, prefix []rawPacket) error {
	for _, rp := range prefix {
		if err := decodePrefixItem(d, rp); err != nil {
			return err
		}
	}
	return nil
}
