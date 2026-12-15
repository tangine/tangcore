//ff:func feature=tango type=parser control=sequence
//ff:what stmtSpanOf — test helper: the statement position fields of a parsed statement as a Span, to compare with tokenSpan
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// stmtSpanOf packs a statement's Line, Col, EndLine and EndCol into a Span.
func stmtSpanOf(line, col, endLine, endCol int) ast.Span {
	return ast.Span{Line: line, Col: col, EndLine: endLine, EndCol: endCol}
}
