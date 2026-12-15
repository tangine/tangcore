//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what Diagnose — every validation error (TGV) and lint warning (TGL) of a Document as one diag.List
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// Diagnose returns the diagnostics of doc: every Validate violation
// (error-severity, TGV codes) in check order, then every Lint warning
// (warning-severity, TGL codes). Positions carry the line only; a caller with
// the source fills the statement span with diag.List.Locate.
func Diagnose(doc *ast.Document) diag.List {
	return append(toList(validationErrs(doc, nil)), lintDiagnostics(doc)...)
}
