//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkNameForms — rejects empty, non-UTF-8, control-character and badly spaced names
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkNameForms rejects every malformed name a document writes (see
// nameFormProblem). The parsers already refuse most of these; Validate
// repeats the check because an AST can also arrive from a .geul stream or a
// program.
func checkNameForms(doc *ast.Document) []error {
	var errs []error
	for _, it := range collectNamedItems(doc) {
		if p := nameFormProblem(it.Name); p != "" {
			errs = append(errs, errAt(doc.Path, it.At, diag.CodeNameProblem, "%s %q %s", it.Kind, it.Name, p))
		}
	}
	return errs
}
