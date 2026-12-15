//ff:func feature=check type=util control=sequence
//ff:what InspectPath — read filesystem metadata and normalize the default working directory
package check

import (
	"os"
	"path/filepath"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func InspectPath(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.OptArg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	if path == "" {
		path = "."
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if err = b.Set(ctx, "path", path); err != nil {
		return err
	}
	if err = b.Set(ctx, "directory", info.IsDir()); err != nil {
		return err
	}
	return b.Set(ctx, "extension", filepath.Ext(path))
}
