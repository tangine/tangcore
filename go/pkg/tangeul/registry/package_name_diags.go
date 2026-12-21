//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what packageNameDiags — one package name per directory (TGV-029) and the package name against the directory name (TGL-005)
package registry

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// packageNameDiags checks the package names the documents of p declare
// (if-else, one level per document): every document must declare the package
// name of p's first document (TGV-029), and a package name other than the
// directory's base name is a warning (TGL-005). Both point at the
// package name in the subject statement (Document.PackageSpan; the document
// path alone when the AST carries no position).
func packageNameDiags(p *tangdownPackage) diag.List {
	if len(p.Docs) == 0 {
		return nil
	}
	first := p.Docs[0]
	base := filepath.Base(p.Abs)
	var out diag.List
	for _, d := range p.Docs {
		if d.AST.Package != first.AST.Package {
			out = append(out, located(diag.Errorf(diag.CodePackageMismatch, d.Path, 0, "package %q differs from package %q declared by %s in the same directory", d.AST.Package, first.AST.Package, first.Path), d.AST.PackageSpan, d.AST.SubjectSpan))
		}
		if d.AST.Package != base {
			out = append(out, located(diag.Warnf(diag.CodePackageDirName, d.Path, 0, "package %q differs from its directory name %q", d.AST.Package, base), d.AST.PackageSpan, d.AST.SubjectSpan))
		}
	}
	return out
}
