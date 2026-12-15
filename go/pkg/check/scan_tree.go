//ff:func feature=check type=util control=sequence
//ff:what ScanTree — check packages below a folder, respecting .tgignore
package check

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ScanTree(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	registerCodecs()
	return b.Set(ctx, "diagnostics", checkDir(path))
}
