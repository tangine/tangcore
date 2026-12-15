//ff:func feature=tango type=validator control=sequence
//ff:what supersedeAt — the source span of a supersede statement
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// supersedeAt returns the span of a supersede statement: its Line, Col, EndLine and EndCol.
func supersedeAt(x ast.Supersede) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
