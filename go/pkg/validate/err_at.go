//ff:func feature=tangdown type=validator control=sequence
//ff:what errAt — build a coded validation diagnostic located at a source span, as an error
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// errAt returns a validation violation as an error: a diag.List holding one
// check-level diagnostic with code (a diag.Code* TGV constant), rendered
// "path:line: message". Its Pos is at's start and End its end (both zero
// where the AST carries no position — a .geul stream, a hand-built AST — or
// for a whole-document problem).
func errAt(path string, at ast.Span, code, format string, args ...any) error {
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Col, d.End = at.Col, diagnostic.Pos{Line: at.EndLine, Col: at.EndCol}
	return diag.List{d}
}
