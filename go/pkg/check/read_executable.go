//ff:func feature=check type=util control=sequence
//ff:what ReadExecutable — load an executable TANGEUL document
package check

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ReadExecutable(ctx toulmin.Context, b toulmin.Backing) error {
	registerCodecs()
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	d, err := loadExecutable(path)
	if err != nil {
		return err
	}
	return b.Set(ctx, "document", d)
}
