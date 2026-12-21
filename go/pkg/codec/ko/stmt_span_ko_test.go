//ff:func feature=tangdown type=parser control=sequence
//ff:what stmtSpanKo — test helper: a statement's Line/Col/EndLine/EndCol as one ast.Span
package ko

import "github.com/tangine/tangcore/go/pkg/ast"

// stmtSpanKo packs the four statement position fields into an ast.Span so
// they compare with wantSpanKo's result.
func stmtSpanKo(line, col, endLine, endCol int) ast.Span {
	return ast.Span{Line: line, Col: col, EndLine: endLine, EndCol: endCol}
}
