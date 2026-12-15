//ff:func feature=tango type=validator control=sequence
//ff:what defAt — the source span of a definition statement
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// defAt returns the span of a definition statement: its Line, Col, EndLine and EndCol.
func defAt(x ast.Definition) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
