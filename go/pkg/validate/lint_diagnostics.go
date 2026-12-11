//ff:func feature=tango type=validator control=sequence
//ff:what lintDiagnostics — every TGL warning of a Document, in rule order
package validate

import (
	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// lintDiagnostics returns the warnings of doc: unguarded Internal do
// statements (TGL-001), certainty gates outside (50%, 100%] (TGL-002/003),
// then time-of-day schedules (TGL-004).
func lintDiagnostics(doc *ast.Document) diag.List {
	warnings := append(unguardedDoWarnings(doc), certaintyGateWarnings(doc)...)
	return append(warnings, clockScheduleWarnings(doc)...)
}
