//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what toList — the collected violations (each a one-diagnostic diag.List built by errAt) as one diag.List
package validate

import "github.com/tangine/tangcore/go/pkg/diag"

// toList returns errs as one diag.List. Every violation is built by errAt, so
// each is a diag.List of one diagnostic.
func toList(errs []error) diag.List {
	out := make(diag.List, 0, len(errs))
	for _, e := range errs {
		out = append(out, e.(diag.List)...)
	}
	return out
}
