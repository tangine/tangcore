//ff:func feature=check type=util control=sequence
//ff:what RejectCustom — return the custom package check summary as an error
package check

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func RejectCustom(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	checks, err := toulmin.Arg[int64](ctx, b, "checks")
	if err != nil {
		return err
	}
	return fmt.Errorf("%s: %d check diagnostics", path, checks)
}
