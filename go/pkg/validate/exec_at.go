//ff:func feature=tangdown type=validator control=sequence
//ff:what execAt — the source span of an exec (do) statement
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// execAt returns the span of an exec (do) statement: its Line, Col, EndLine and EndCol.
func execAt(x ast.Exec) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
