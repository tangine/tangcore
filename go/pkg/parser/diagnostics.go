//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what diagnostics — turn the parser's collected error into a diag.List located in the source
package parser

import (
	"github.com/tangine/tangcore/go/pkg/diag"
)

// diagnostics converts err — a *lineError or an *errorList of them, as
// ParseSource collects — into a diag.List whose entries carry the statement
// span of their line in src (diag.List.Locate). The list's text is exactly
// err's text, one "path:line: message" per line.
func diagnostics(err error, src string) error {
	var errs []error
	errs = appendError(errs, err)
	out := make(diag.List, len(errs))
	for i, e := range errs {
		le := e.(*lineError)
		out[i] = diag.Errorf(le.Code, le.Path, le.Line, "%s", le.Msg)
	}
	return out.Locate([]byte(src))
}
