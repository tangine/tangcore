//ff:func feature=tango type=validator control=sequence
//ff:what warnAt — build a coded lint warning located at a source span
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// warnAt returns a lint finding as a warning-severity diag.Diagnostic with
// code (a diag.Code* TGL constant), its Pos at's start and End at's end (zero
// where the AST carries no position).
func warnAt(path string, at ast.Span, code, format string, args ...any) diag.Diagnostic {
	d := diag.Warnf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diag.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
