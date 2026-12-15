//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkPackage — the package check of a directory with PackageOptions, returning the documents it read with the diagnostics
package registry

import (
	"path/filepath"

	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// checkPackage is CheckPackage told opts (PackageOptions): the context read
// order check (contextOrderDiags, TGV-041) runs after the document rules
// with opts.HostKeys.
func checkPackage(dir string, opts PackageOptions) (docs []*ast.Document, diags diag.List) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, diag.List{diag.Errorf(diag.CodePackageLoad, dir, 0, "cannot read TANGO package directory: %v", err)}
	}
	l := &packageLoader{files: opts.Files, pkgs: make(map[string]*tangoPackage)}
	root := l.load(filepath.Clean(dir), abs)
	if root.Err != nil {
		return nil, diag.List{diag.Errorf(diag.CodePackageLoad, root.Dir, 0, "cannot read TANGO package directory: %v", root.Err)}
	}
	out := append(diag.List{}, root.Diags...)
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	actions["packageNameDiags"] = func() error { out = append(out, packageNameDiags(root)...); return nil }
	actions["duplicateNameDiags"] = func() error { out = append(out, duplicateNameDiags(root)...); return nil }
	actions["duplicateDocDiags"] = func() error { out = append(out, duplicateDocDiags(root)...); return nil }
	actions["identCollisionDiags"] = func() error { out = append(out, identCollisionDiags(root)...); return nil }
	actions["memberDiags"] = func() error { out = append(out, memberDiags(root)...); return nil }
	actions["contextOrderDiags"] = func() error { out = append(out, contextOrderDiags(root, opts)...); return nil }
	actions["crossDocCycleDiags"] = func() error { out = append(out, crossDocCycleDiags(l, root)...); return nil }
	if err := check.InspectPackage(ctx, nil); err != nil {
		panic(err)
	}
	for _, d := range root.Docs {
		docs = append(docs, d.AST)
	}
	return docs, append(out, l.cycles...)
}
