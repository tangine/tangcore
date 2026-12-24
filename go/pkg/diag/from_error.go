//ff:func feature=tangdown type=util control=sequence
//ff:what FromError — recover the diagnostics carried by an error returned by tangdown (a List)
package diag

import "errors"

// FromError returns the diagnostics carried by err: the List it is or wraps.
// ok is false (and the list nil) when err is nil or carries none.
func FromError(err error) (List, bool) {
	var l List
	if errors.As(err, &l) {
		return l, true
	}
	return nil, false
}
