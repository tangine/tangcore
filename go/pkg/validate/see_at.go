//ff:func feature=tango type=validator control=sequence
//ff:what seeAt — the source span of a See statement
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// seeAt returns the span of a See statement: its Line, Col, EndLine and EndCol.
func seeAt(x ast.See) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
