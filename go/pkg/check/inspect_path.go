//ff:func feature=check type=util control=sequence
//ff:what InspectPath — read filesystem metadata and normalize the default working directory
package check

import (
	"os"
	"path/filepath"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func InspectPath(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.OptArg[string](ctx, b, "path")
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
