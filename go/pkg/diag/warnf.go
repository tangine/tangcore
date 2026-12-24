//ff:func feature=tangdown type=util control=sequence
//ff:what Warnf — build a lint-level Diagnostic (a warning) at a line
package diag

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Warnf returns a LevelLint diagnostic, which is advisory, with code at line
// of path; the message is fmt.Sprintf(format, args...). Phase, Advice and
// Basis stay empty.
func Warnf(code, path string, line int, format string, args ...any) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path, Line: line}, Level: diagnostic.LevelLint, Code: code, Message: fmt.Sprintf(format, args...)}
}
