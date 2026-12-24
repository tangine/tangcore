//ff:func feature=tangdown type=util control=sequence
//ff:what packageReadErr — why a referenced TANGDOWN package cannot be used: its directory or one of its documents cannot be read
package registry

import "fmt"

// packageReadErr returns nil when every part of p was read, else the reason
// (if-else, one level): the directory's read error, or the first problem of a
// document that could not be read.
func packageReadErr(p *tangdownPackage) error {
	if p.Err != nil {
		return p.Err
	}
	if len(p.Diags) > 0 {
		return fmt.Errorf("document cannot be read: %s", p.Diags[:1].Error())
	}
	return nil
}
