//ff:func feature=tangdown type=util control=sequence pattern=error-collection
//ff:what newMultiError — wrap collected violations into one diag.List error, or nil if none
package validate

// newMultiError returns nil when errs is empty, otherwise the violations as a
// diag.List error (toList) whose text joins every message, one per line
// (pattern=error-collection).
func newMultiError(errs []error) error {
	return toList(errs).Err()
}
