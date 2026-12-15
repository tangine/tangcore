//ff:func feature=tango type=validator control=sequence
//ff:what errAt — build a coded validation diagnostic located at a source span
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// errAt returns a validation violation as an error-severity diag.Diagnostic
// with code (a diag.Code* TGV constant), rendered "path:line: message": Pos
// is at's start and End its end (both zero where the AST carries no
// position — a .geul stream, a hand-built AST — or for a whole-document
// problem).
func errAt(path string, at ast.Span, code, format string, args ...any) error {
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diag.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
