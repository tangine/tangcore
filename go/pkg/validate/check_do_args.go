//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkDoArgs — syntax-level checks of do arguments/output (duplicate names, misplaced arguments)
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkDoArgs runs the syntax-level checks of every execution statement's (case
// edge, provides-body or internal-body do) arguments
// and output (doArgErrs): arguments are named, so a name may appear once; only a
// do edge carries arguments or an output; names and ctx keys must not be empty.
func checkDoArgs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, e := range c.Execs {
			errs = append(errs, doArgErrs(doc.Path, fmt.Sprintf("case %q", c.Name), e)...)
		}
	}
	for _, o := range bodyExecs(doc) {
		errs = append(errs, doArgErrs(doc.Path, o.Owner, o.Exec)...)
	}
	return errs
}
