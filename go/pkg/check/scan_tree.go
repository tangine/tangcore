//ff:func feature=check type=util control=sequence
//ff:what ScanTree — check packages below a folder, respecting .tgignore
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ScanTree(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	registerCodecs()
	return b.Set(ctx, "diagnostics", checkDir(path))
}
