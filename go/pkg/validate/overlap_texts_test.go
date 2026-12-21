//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what overlapTexts — the texts of collected errors, for comparing in tests
package validate

// overlapTexts returns the Error text of every err, in order.
func overlapTexts(errs []error) []string {
	out := make([]string, len(errs))
	for i, e := range errs {
		out[i] = e.Error()
	}
	return out
}
