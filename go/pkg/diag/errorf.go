//ff:func feature=tangdown type=util control=sequence
//ff:what Errorf — build an error-severity Diagnostic at a line
package diag

import "fmt"

// Errorf returns an error-severity Diagnostic with code at line of path; the
// message is fmt.Sprintf(format, args...).
func Errorf(code, path string, line int, format string, args ...any) Diagnostic {
	return Diagnostic{Code: code, Severity: Error, Path: path, Pos: Pos{Line: line}, Message: fmt.Sprintf(format, args...)}
}
