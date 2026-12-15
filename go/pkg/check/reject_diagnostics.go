//ff:func feature=check type=util control=sequence
//ff:what RejectDiagnostics — return the ordered diagnostics as the error text
package check

import (
	"errors"
	"strings"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func RejectDiagnostics(ctx toulmin.Context, b toulmin.Backing) error {
	lines, err := toulmin.Arg[[]string](ctx, b, "lines")
	if err != nil {
		return err
	}
	return errors.New(strings.Join(lines, "\n"))
}
