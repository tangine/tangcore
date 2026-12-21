//ff:func feature=tangdown type=validator control=sequence
//ff:what endpointAt — the source span of an endpoint statement
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// endpointAt returns the span of an endpoint statement: its Line, Col, EndLine and EndCol.
func endpointAt(x ast.Endpoint) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
