//ff:func feature=tango type=validator control=sequence
//ff:what internalAt — the source span of an internal trigger statement
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// internalAt returns the span of an internal trigger statement: its Line, Col, EndLine and EndCol.
func internalAt(x ast.Internal) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
