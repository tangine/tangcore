//ff:func feature=tango type=util control=sequence
//ff:what errLine — the line number of a violation of path, or 0 when it has none
package validate

import (
	"errors"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// errLine returns the line of a violation built by errAt for the given path.
// A violation of another path, or an error that is not a diag.Diagnostic,
// sorts as line 0.
func errLine(path string, err error) int {
	var d diag.Diagnostic
	if !errors.As(err, &d) || d.Path != path {
		return 0
	}
	return d.Pos.Line
}
