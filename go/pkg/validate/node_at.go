//ff:func feature=tangdown type=validator control=sequence
//ff:what nodeAt — the source span of a node statement
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// nodeAt returns the span of a node statement: its Line, Col, EndLine and EndCol.
func nodeAt(x ast.Node) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
