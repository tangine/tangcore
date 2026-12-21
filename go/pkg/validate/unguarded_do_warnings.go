//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what unguardedDoWarnings — warns about internal-body do statements with no once guard
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// unguardedDoWarnings warns about every do statement in a tangdown:Internal body
// (an `every` tick or an `on` event, both of which fire repeatedly) that has
// no `once` guard (spec §tick idempotency requirement). A do statement of
// another kind is a Validate error, not a lint subject.
func unguardedDoWarnings(doc *ast.Document) diag.List {
	var warnings diag.List
	for _, in := range doc.Internals {
		for _, e := range in.Execs {
			if !violates(check.CheckingUnguardedaction, map[string]any{"doAction": e.Kind == ast.DoExec, "once": e.Once}) {
				continue
			}
			warnings = append(warnings, warnAt(doc.Path, execAt(e), diag.CodeUnguardedInternalDo,
				"%s: do %s has no once guard and runs on every tangdown:Internal trigger",
				internalOwner(in), refString(e.Func)))
		}
	}
	return warnings
}
