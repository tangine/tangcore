//ff:func feature=check type=util control=sequence
//ff:what ScanCustom — collect diagnostics from Go host functions
package check

import (
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ScanCustom(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	_, diags := custom.ParseDir(path)
	return b.Set(ctx, "diagnostics", diags)
}
