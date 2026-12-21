//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=recursive
//ff:what argEntriesErrs — the violations of the entries of one argument object/array (names, duplicate keys, values)
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// argEntriesErrs checks the entries items of a container of kind (the argument
// block itself is an object at depth 1 with at == "") written at the entry path
// at: an object's entries need a non-empty name that appears once in that
// object (argNameErr); each entry's value is then checked by argValueErrs at
// depth+1, under the entry path `at.name` (object field) or `at[i]` (array
// element).
func argEntriesErrs(s argSite, at string, kind ast.DoArgKind, depth int, items []ast.DoArg) []error {
	var errs []error
	seen := make(map[string]bool)
	for i, a := range items {
		p := fmt.Sprintf("%s[%d]", at, i)
		if kind == ast.ObjectArg {
			p = joinArgPath(at, a.Name)
		}
		if err := argNameErr(s, at, p, kind, a, seen); err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, argValueErrs(s, p, kind, depth+1, a)...)
	}
	return errs
}
