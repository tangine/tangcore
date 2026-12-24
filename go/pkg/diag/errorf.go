//ff:func feature=tangdown type=util control=sequence
//ff:what Errorf — build a check-level Diagnostic (an error) at a line
package diag

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Errorf returns a LevelCheck diagnostic, which rejects the document, with
// code at line of path; the message is fmt.Sprintf(format, args...). Phase,
// Advice and Basis stay empty.
func Errorf(code, path string, line int, format string, args ...any) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path, Line: line}, Level: diagnostic.LevelCheck, Code: code, Message: fmt.Sprintf(format, args...)}
}
