//ff:func feature=check type=util control=sequence
//ff:what RejectFile — report that a host package folder is required
package check

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func RejectFile(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	return fmt.Errorf("%s: not a folder", path)
}
