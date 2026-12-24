//ff:func feature=tangdown type=validator control=sequence
//ff:what warnAt — build a coded lint warning located at a source span
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// warnAt returns a lint finding as a lint-level diagnostic.Diagnostic with
// code (a diag.Code* TGL constant), its Pos at's start and End at's end (zero
// where the AST carries no position).
func warnAt(path string, at ast.Span, code, format string, args ...any) diagnostic.Diagnostic {
	d := diag.Warnf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diagnostic.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
