//ff:func feature=tango type=codegen control=sequence
//ff:what locatedErr — a coded error diagnostic at a part of a statement, or at the statement when the part has no position
package gen

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// locatedErr returns an error-severity diagnostic with code located at sub,
// the span of the part of the statement the problem is about (a reference,
// an argument or output name), or at stmt, the statement's span, when the
// parser did not locate sub. Pos is the start, End the (exclusive) end.
func locatedErr(code, path string, sub, stmt ast.Span, format string, args ...any) diag.Diagnostic {
	at := sub
	if at.Line == 0 {
		at = stmt
	}
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diag.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
