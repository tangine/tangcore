//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what Validate — validates a Document, collecting every violation into one diag.List error
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// Validate runs every TGV rule (DIAGNOSTICS.ko.md §검증 규칙서) on doc and
// returns every violation as one error — a diag.List whose text is one
// "path:line: message" per violation — or nil when doc has none. Diagnose
// returns the same violations, followed by the Lint warnings.
func Validate(doc *ast.Document) error {
	return newMultiError(validationErrs(doc, nil))
}
