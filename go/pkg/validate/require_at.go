//ff:func feature=tango type=validator control=sequence
//ff:what requireAt — the source span of a required-field statement
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// requireAt returns the span of a required-field statement: its Line, Col, EndLine and EndCol.
func requireAt(x ast.Require) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
