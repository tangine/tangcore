//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what CheckPackage — the package check of a directory, returning the documents it read with the diagnostics
package registry

import (
	"path/filepath"

	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// CheckPackage runs the package check DiagnosePackage describes on directory
// dir and also returns docs, the ASTs of the package's documents that were
// read (file name order; a document that cannot be read or parsed is left out
// and reported in diags). Each AST's Path is dir joined with the file name. A
// directory that cannot be read gives no documents and one TGV-032; a
// directory without TANGO documents gives neither documents nor diagnostics.
// docs is what gen.GeneratePackage takes once diags holds no error.
func CheckPackage(dir string) (docs []*ast.Document, diags diag.List) {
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
	out = append(out, crossDocCycleDiags(l, root)...)
	for _, d := range root.Docs {
		docs = append(docs, d.AST)
	}
	return docs, append(out, l.cycles...)
}
