//ff:func feature=tangdown type=validator control=sequence
//ff:what orStmt — a sub-element's span, or its statement's when the sub-element has none
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// orStmt returns sub when it is known (the parser filled it) and stmt, the
// span of the statement holding it, otherwise — so a diagnostic about a name,
// reference or argument points at that part when it can.
func orStmt(sub, stmt ast.Span) ast.Span {
	if sub.Line == 0 {
		return stmt
	}
	return sub
}
