//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=recursive
//ff:what flattenErrorsKo — expand joined errors into a flat list, dropping nils
package ko

// flattenErrorsKo expands every errors.Join-style error (Unwrap() []error) in
// errs into its members, recursively, and drops nil entries.
func flattenErrorsKo(errs []error) []error {
	var out []error
	for _, err := range errs {
		if j, ok := err.(interface{ Unwrap() []error }); ok {
			out = append(out, flattenErrorsKo(j.Unwrap())...)
			continue
		}
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}
