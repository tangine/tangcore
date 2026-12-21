//ff:func feature=tangdown type=util control=sequence
//ff:what FromError — recover the diagnostics carried by an error returned by tangdown (a List or a Diagnostic)
package diag

import "errors"

// FromError returns the diagnostics carried by err: the List or the single
// Diagnostic it is or wraps. ok is false (and the list nil) when err is nil or
// carries neither.
func FromError(err error) (List, bool) {
	var l List
	if errors.As(err, &l) {
		return l, true
	}
	var d Diagnostic
	if errors.As(err, &d) {
		return List{d}, true
	}
	return nil, false
}
