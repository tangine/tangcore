//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what diagnosticsKo — turn Encode's collected KO parse error into a diag.List located in the source
package ko

import (
	"github.com/tangine/tangcore/go/pkg/diag"
)

// diagnosticsKo converts err — a *posErrorKo or an errors.Join of them, as the
// KO parser collects — into a diag.List whose entries carry the statement span
// of their line in src (diag.List.Locate). The list's text is exactly err's
// text, one "path:N: message" per line.
func diagnosticsKo(err error, src []byte) error {
	flat := flattenErrorsKo([]error{err})
	out := make(diag.List, len(flat))
	for i, e := range flat {
		pe := e.(*posErrorKo)
		out[i] = diag.Errorf(pe.Code, pe.Path, pe.Line, "%s", pe.Msg)
	}
	return out.Locate(src)
}
