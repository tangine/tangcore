//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what ValidateReferences — only the dangling-reference checks, for encode to run on the freshly parsed .md AST
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// ValidateReferences runs only the reference checks (referenceErrs) and
// returns every violation in one error, nil when all references resolve.
// `tangdown encode` calls it on the parsed .md AST — whose lines are still the
// .md lines — before saving, because the .geul stream cannot represent a
// dangling reference and would otherwise fail on the first one without a
// location. Every other check (cycles, undo-without-do, ...) stays in
// Validate, run by `tangdown check md`. Violations are reported in .md line order.
func ValidateReferences(doc *ast.Document) error {
	return newMultiError(sortErrsByLine(doc.Path, referenceErrs(doc, nil)))
}
