//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what joinErrorsKo — flatten, order by line, de-duplicate, and join collected KO diagnostics
package ko

import (
	"errors"
	"sort"
)

// joinErrorsKo flattens errs, orders them by source line (stable, so same-line
// diagnostics keep discovery order), drops exact duplicates, and joins them into
// one error whose text is one "path:N: message" per line. It returns nil when
// no diagnostic remains.
func joinErrorsKo(errs []error) error {
	flat := flattenErrorsKo(errs)
	sort.SliceStable(flat, func(i, j int) bool { return errorLineKo(flat[i]) < errorLineKo(flat[j]) })
	seen := map[string]bool{}
	var out []error
	for _, err := range flat {
		if !seen[err.Error()] {
			seen[err.Error()] = true
			out = append(out, err)
		}
	}
	return errors.Join(out...)
}
