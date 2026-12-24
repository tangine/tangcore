//ff:func feature=tangdown type=util control=sequence
//ff:what located — places a diagnostic at a part of a statement, or at the statement when the part has no position
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// located returns d placed at sub, the span of the part of a statement the
// problem is about (a name, a See path), or at stmt when the parser did not
// locate sub: Line and Col are the start, End the (exclusive) end. Both zero leave d
// at its path alone (a .geul or hand-built document).
func located(d diagnostic.Diagnostic, sub, stmt ast.Span) diagnostic.Diagnostic {
	at := sub
	if at.Line == 0 {
		at = stmt
	}
	d.Line, d.Col, d.End = at.Line, at.Col, diagnostic.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
