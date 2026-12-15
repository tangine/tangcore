//ff:func feature=tango type=util control=sequence
//ff:what located — places a diagnostic at a part of a statement, or at the statement when the part has no position
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// located returns d placed at sub, the span of the part of a statement the
// problem is about (a name, a See path), or at stmt when the parser did not
// locate sub: Pos is the start, End the (exclusive) end. Both zero leave d
// at its path alone (a .geul or hand-built document).
func located(d diag.Diagnostic, sub, stmt ast.Span) diag.Diagnostic {
	at := sub
	if at.Line == 0 {
		at = stmt
	}
	d.Pos, d.End = diag.Pos{Line: at.Line, Col: at.Col}, diag.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
