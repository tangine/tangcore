//ff:func feature=cli type=model control=sequence
//ff:what usageError.Error — the wrapped error's message
package tangocli

// Error implements the error interface with the wrapped error's message.
func (u *usageError) Error() string {
	return u.err.Error()
}
