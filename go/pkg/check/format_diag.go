//ff:func feature=check type=command control=sequence
//ff:what formatDiag — one diagnostic as the check output line "path:line:col: CODE severity: message"
package check

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// formatDiag renders d as one line of `tangdown check md` output:
// "path:line:col: CODE severity: message". The severity is "error" for
// LevelCheck and "warning" for LevelLint. It is a line of diag.List.Error
// ("path:line: message") with the column and the code and severity added;
// an unknown line or column is 0.
func formatDiag(d diagnostic.Diagnostic) string {
	severity := "error"
	if d.Level == diagnostic.LevelLint {
		severity = "warning"
	}
	return fmt.Sprintf("%s:%d:%d: %s %s: %s", d.File, d.Line, d.Col, d.Code, severity, d.Message)
}
