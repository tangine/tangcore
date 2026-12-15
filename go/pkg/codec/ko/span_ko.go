//ff:func feature=tango type=parser control=sequence
//ff:what spanKo — the ast.Span of the one-line byte range [start, end) on line
package ko

import "github.com/toulminhq/tangocore/go/pkg/ast"

// spanKo returns the span of the bytes [start, end) of line: start and end
// are 1-based byte columns, end exclusive.
func spanKo(line, start, end int) ast.Span {
	return ast.Span{Line: line, Col: start, EndLine: line, EndCol: end}
}
