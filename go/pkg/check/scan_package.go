//ff:func feature=check type=util control=sequence
//ff:what ScanPackage — check the package containing a Markdown file before generation
package check

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ScanPackage(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	registerCodecs()
	docs, diags := registry.CheckPackage(filepath.Dir(path))
	return b.Set(ctx, "diagnostics", append(diags, funcsErrs(diags, docs)...))
}
