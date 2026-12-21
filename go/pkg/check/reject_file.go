//ff:func feature=check type=util control=sequence
//ff:what RejectFile — report that a host package folder is required
package check

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func RejectFile(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	return fmt.Errorf("%s: not a folder", path)
}
