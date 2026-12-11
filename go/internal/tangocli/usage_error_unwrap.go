//ff:func feature=cli type=model control=sequence
//ff:what usageError.Unwrap — exposes the wrapped error to errors.Is/As
package tangocli

// Unwrap returns the wrapped error.
func (u *usageError) Unwrap() error {
	return u.err
}
