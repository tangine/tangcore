//ff:func feature=check type=util control=sequence
//ff:what ReadExecutable — load an executable TANGEUL document
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ReadExecutable(ctx tangine.Context, b tangine.Backing) error {
	registerCodecs()
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	d, err := loadExecutable(path)
	if err != nil {
		return err
	}
	return b.Set(ctx, "document", d)
}
