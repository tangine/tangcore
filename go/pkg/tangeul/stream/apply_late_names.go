//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what applyLateNames — fill every deferred node-name reference, erroring on an undeclared Edge Id
package stream

import "fmt"

// applyLateNames resolves each queued reference through the node names the
// whole stream declared. A reference to an Edge Id no node declared (a damaged
// stream) is an error rather than an empty name.
func applyLateNames(d *dec) error {
	for _, l := range d.late {
		name, ok := d.nodeName[l.tid]
		if !ok {
			return fmt.Errorf("tangeul/stream: %s references undeclared node Edge Id %d", l.what, l.tid)
		}
		l.set(name)
	}
	return nil
}
