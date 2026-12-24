//ff:func feature=check type=command control=sequence
//ff:what seePathErr — a coded error located at a See's package path
package check

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// seePathErr returns a check-level diagnostic with code in document path,
// located at the package path of See s (s.PackageSpan: Pos its start, End its
// end). A document read from .md always has it; one read from .geul carries
// no positions, so the diagnostic then has the path alone, like its See.
func seePathErr(path string, s ast.See, code, format string, args ...any) diagnostic.Diagnostic {
	at := s.PackageSpan
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diagnostic.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
