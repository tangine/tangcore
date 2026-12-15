//ff:func feature=check type=util control=sequence
//ff:what GeneratePackages — translate the selected Markdown package or directory to Go
package check

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func GeneratePackages(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	directory, err := toulmin.Arg[bool](ctx, b, "directory")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	return genPackages(path, directory, out)
}
