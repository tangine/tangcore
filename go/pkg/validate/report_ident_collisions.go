//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=error-collection
//ff:what reportIdentCollisions — reports every entry whose Go identifier is already taken in the same scope
package validate

import "github.com/tangine/tangcore/go/pkg/diag"

// reportIdentCollisions walks entries in order (reserved identifiers first)
// and reports each entry whose Ident an earlier entry with a different owner
// already took: `<scope><owner> becomes Go identifier "x", colliding with
// <earlier owner>`. Entries of the same owner (a duplicate declaration,
// reported elsewhere) are skipped, and each owner pair is reported once.
func reportIdentCollisions(path, scope string, entries []goIdentEntry) []error {
	first := make(map[string]goIdentEntry)
	reported := make(map[[2]string]bool)
	var errs []error
	for _, e := range entries {
		prev, ok := first[e.Ident]
		if !ok {
			first[e.Ident] = e
			continue
		}
		key := [2]string{prev.Owner, e.Owner}
		if prev.Owner == e.Owner || reported[key] {
			continue
		}
		reported[key] = true
		errs = append(errs, errAt(path, e.At, diag.CodeIdentCollision, "%s%s becomes Go identifier %q, colliding with %s", scope, e.Owner, e.Ident, prev.Owner))
	}
	return errs
}
