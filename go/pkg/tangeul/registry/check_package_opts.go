//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkPackage — the package check of a directory with PackageOptions, returning the documents it read with the diagnostics
package registry

import (
	"path/filepath"

	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// checkPackage is CheckPackage told opts (PackageOptions): the context read
// order check (contextOrderDiags, TGV-041) runs after the document rules
// with opts.HostKeys.
func checkPackage(dir string, opts PackageOptions) (docs []*ast.Document, diags diag.List) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, diag.List{diag.Errorf(diag.CodePackageLoad, dir, 0, "cannot read TANGO package directory: %v", err)}
	}
	l := &packageLoader{pkgs: make(map[string]*tangoPackage)}
	root := l.load(filepath.Clean(dir), abs)
	if root.Err != nil {
		return nil, diag.List{diag.Errorf(diag.CodePackageLoad, root.Dir, 0, "cannot read TANGO package directory: %v", root.Err)}
	}
	out := append(diag.List{}, root.Diags...)
	out = append(out, packageNameDiags(root)...)
	out = append(out, duplicateNameDiags(root)...)
	out = append(out, duplicateDocDiags(root)...)
	out = append(out, identCollisionDiags(root)...)
	out = append(out, memberDiags(root)...)
	out = append(out, contextOrderDiags(root, opts)...)
	out = append(out, crossDocCycleDiags(l, root)...)
	for _, d := range root.Docs {
		docs = append(docs, d.AST)
	}
	return docs, append(out, l.cycles...)
}
