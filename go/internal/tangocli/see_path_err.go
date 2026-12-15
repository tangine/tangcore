//ff:func feature=cli type=command control=sequence
//ff:what seePathErr — a coded error located at a See's package path
package tangocli

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// seePathErr returns an error-severity diagnostic with code in document path,
// located at the package path of See s (s.PackageSpan: Pos its start, End its
// end). A document read from .md always has it; one read from .geul carries
// no positions, so the diagnostic then has the path alone, like its See.
func seePathErr(path string, s ast.See, code, format string, args ...any) diag.Diagnostic {
	at := s.PackageSpan
	d := diag.Errorf(code, path, at.Line, format, args...)
	d.Pos.Col, d.End = at.Col, diag.Pos{Line: at.EndLine, Col: at.EndCol}
	return d
}
