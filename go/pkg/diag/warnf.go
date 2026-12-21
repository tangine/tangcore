//ff:func feature=tangdown type=util control=sequence
//ff:what Warnf — build a warning-severity Diagnostic at a line
package diag

import "fmt"

// Warnf returns a warning-severity Diagnostic with code at line of path; the
// message is fmt.Sprintf(format, args...).
func Warnf(code, path string, line int, format string, args ...any) Diagnostic {
	return Diagnostic{Code: code, Severity: Warning, Path: path, Pos: Pos{Line: line}, Message: fmt.Sprintf(format, args...)}
}
