//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what toList — the collected violations (each a diag.Diagnostic built by errAt) as a diag.List
package validate

import "github.com/tangine/tangcore/go/pkg/diag"

// toList returns errs as a diag.List. Every violation is built by errAt, so
// each is a diag.Diagnostic.
func toList(errs []error) diag.List {
	out := make(diag.List, len(errs))
	for i, e := range errs {
		out[i] = e.(diag.Diagnostic)
	}
	return out
}
