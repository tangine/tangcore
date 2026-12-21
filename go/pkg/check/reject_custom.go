//ff:func feature=check type=util control=sequence
//ff:what RejectCustom — return the custom package check summary as an error
package check

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func RejectCustom(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	checks, err := tangine.Arg[int64](ctx, b, "checks")
	if err != nil {
		return err
	}
	return fmt.Errorf("%s: %d check diagnostics", path, checks)
}
