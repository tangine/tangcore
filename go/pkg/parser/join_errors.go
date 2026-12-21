//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=error-collection
//ff:what joinErrors — merge collected diagnostics into one error, in line order without duplicates
package parser

import "sort"

// joinErrors returns nil for no errors, the error itself for one, and an
// *errorList otherwise. Diagnostics are stably sorted by line and exact
// duplicates (same rendered text) are dropped.
func joinErrors(errs []error) error {
	sorted := append([]error(nil), errs...)
	sort.SliceStable(sorted, func(i, j int) bool { return errorLine(sorted[i]) < errorLine(sorted[j]) })
	var out []error
	seen := map[string]bool{}
	for _, e := range sorted {
		if seen[e.Error()] {
			continue
		}
		seen[e.Error()] = true
		out = append(out, e)
	}
	if len(out) <= 1 {
		return firstError(out)
	}
	return &errorList{errs: out}
}
