//ff:func feature=cli type=command control=sequence
//ff:what formatDiag — one diagnostic as the check output line "path:line:col: CODE severity: message"
package tangocli

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// formatDiag renders d as one line of `tango check md` output:
// "path:line:col: CODE severity: message". It is diag.Diagnostic.Error
// ("path:line: message") with the column and the code and severity added;
// an unknown line or column is 0.
func formatDiag(d diag.Diagnostic) string {
	return fmt.Sprintf("%s:%d:%d: %s %s: %s", d.Path, d.Pos.Line, d.Pos.Col, d.Code, d.Severity, d.Message)
}
