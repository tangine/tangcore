//ff:func feature=tangdown type=codegen control=sequence
//ff:what locatedErr — a coded error diagnostic at a part of a statement, or at the statement when the part has no position
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// locatedErr returns a check-level diagnostic with code located at sub,
// the span of the part of the statement the problem is about (a reference,
// an argument or output name), or at stmt, the statement's span, when the
// parser did not locate sub. Pos is the start, End the (exclusive) end.
func locatedErr(code, path string, sub, stmt ast.Span, format string, args ...any) diagnostic.Diagnostic {
	at := sub
	if at.Line == 0 {
		at = stmt
	}
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diagnostic.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
