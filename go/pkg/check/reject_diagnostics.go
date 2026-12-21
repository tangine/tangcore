//ff:func feature=check type=util control=sequence
//ff:what RejectDiagnostics — return the ordered diagnostics as the error text
package check

import (
	"errors"
	"strings"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func RejectDiagnostics(ctx tangine.Context, b tangine.Backing) error {
	lines, err := tangine.Arg[[]string](ctx, b, "lines")
	if err != nil {
		return err
	}
	return errors.New(strings.Join(lines, "\n"))
}
