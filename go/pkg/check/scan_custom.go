//ff:func feature=check type=util control=sequence
//ff:what ScanCustom — collect diagnostics from Go host functions
package check

import (
	"github.com/toulminhq/tangocore/go/pkg/custom"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ScanCustom(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	_, diags := custom.ParseDir(path)
	return b.Set(ctx, "diagnostics", diags)
}
