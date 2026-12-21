//ff:func feature=tangdown type=util control=sequence
//ff:what caseNameAt — the span of a case's name, or of its head statement
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNameAt returns the span of c's name (nameAt over its head statement).
func caseNameAt(c ast.Case) ast.Span {
	return nameAt(c.NameSpan, c.Line, c.Col, c.EndLine, c.EndCol)
}
