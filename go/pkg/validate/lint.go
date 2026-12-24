//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what Lint — non-fatal advisories as text (tick-idempotency guards, unreachable/redundant certainty gates, time-of-day schedules)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// Lint returns the TGL warnings of doc (lintDiagnostics) as text, one
// "path:line: warning: message" each: a missing `once` guard on a do in a
// tangdown:Internal body, a certainty gate outside a firing handler's reachable
// range (50%, 100%], and a time-of-day `every` schedule, which gen does not
// support. Diagnose returns the same warnings with their codes.
func Lint(doc *ast.Document) []string {
	var out []string
	for _, d := range lintDiagnostics(doc) {
		out = append(out, diag.List{d}.Error())
	}
	return out
}
