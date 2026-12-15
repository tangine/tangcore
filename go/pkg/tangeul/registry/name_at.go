//ff:func feature=tango type=util control=sequence
//ff:what nameAt — a name's span, or its statement's (line, col, end) when the parser did not locate the name
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// nameAt returns name, the span of a declared name, when the parser located
// it, and otherwise the span of its statement from line, col, endLine and
// endCol.
func nameAt(name ast.Span, line, col, endLine, endCol int) ast.Span {
	if name.Line != 0 {
		return name
	}
	return ast.Span{Line: line, Col: col, EndLine: endLine, EndCol: endCol}
}
