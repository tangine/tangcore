//ff:func feature=check type=util control=sequence
//ff:what ScanPackage — check the package containing a Markdown file before generation
package check

import (
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func ScanPackage(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	registerCodecs()
	docs, diags := registry.CheckPackage(filepath.Dir(path))
	return b.Set(ctx, "diagnostics", append(diags, funcsErrs(diags, docs)...))
}
