//ff:func feature=tangdown type=util control=selection
//ff:what Diagnostic.Error — render as "path:line: message" ("path:line: warning: message" for a warning)
package diag

import "fmt"

// Error renders d the way tangdown always printed its diagnostics:
// "path:line: message", with "warning: " before the message of a warning.
// The code is not part of the text, so callers that split the text keep
// working.
func (d Diagnostic) Error() string {
	if d.Severity == Warning {
		return fmt.Sprintf("%s:%d: warning: %s", d.Path, d.Pos.Line, d.Message)
	}
	return fmt.Sprintf("%s:%d: %s", d.Path, d.Pos.Line, d.Message)
}
