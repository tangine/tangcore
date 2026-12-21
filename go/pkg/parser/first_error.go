//ff:func feature=tangdown type=parser control=sequence
//ff:what firstError — return the first collected error, or nil
package parser

// firstError returns errs[0], or nil when nothing was collected.
func firstError(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	return errs[0]
}
