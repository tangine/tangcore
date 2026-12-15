//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkDir — the package check of every TANGO package under a directory, its Sees of ignored packages, and the Funcs errors of the packages without errors
package tangocli

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// checkDir checks every TANGO package under root that the walk keeps
// (walkPackages: root included, recursively, .tgignore applied; directories
// without TANGO documents are not packages): each gets registry.CheckPackage
// and TGV-039 for a See naming a package the walk left out
// (ignoredSeeDiags), and the documents of a package whose diagnostics hold
// no error get the gen.CheckFuncs check (funcsErrs).
func checkDir(root string) diag.List {
	kept, excluded := walkPackages(root)
	out := make(map[string]bool, len(excluded))
	for _, d := range excluded {
		out[d] = true
	}
	var diags diag.List
	ctx := toulmin.NewContext()
	folders := make([]func() error, 0, len(kept))
	for _, dir := range kept {
		folders = append(folders, func() error {
			docs, ds := registry.CheckPackage(dir)
			ds = append(ds, ignoredSeeDiags(docs, out)...)
			diags = append(diags, ds...)
			diags = append(diags, funcsErrs(ds, docs)...)
			return nil
		})
	}
	ctx.Set("folders", folders)
	if err := check.InspectPackages(ctx, nil); err != nil {
		panic(err)
	}
	return diags
}
