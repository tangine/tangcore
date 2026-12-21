//ff:func feature=check type=util control=sequence
//ff:what GeneratePackages — translate the selected Markdown package or directory to Go
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func GeneratePackages(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	directory, err := tangine.Arg[bool](ctx, b, "directory")
	if err != nil {
		return err
	}
	out, err := tangine.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	return genPackages(path, directory, out)
}
