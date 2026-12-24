//ff:func feature=tangdown type=util control=sequence
//ff:what errorText — a diagnostic as "path:line: message" ("path:line: warning: message" for a warning)
package diag

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// errorText renders d the way tangdown always printed its diagnostics:
// "path:line: message", with "warning: " before the message of a warning.
// The code is not part of the text, so callers that split the text keep
// working.
func errorText(d diagnostic.Diagnostic) string {
	if d.Level == diagnostic.LevelLint {
		return fmt.Sprintf("%s:%d: warning: %s", d.File, d.Line, d.Message)
	}
	return fmt.Sprintf("%s:%d: %s", d.File, d.Line, d.Message)
}
