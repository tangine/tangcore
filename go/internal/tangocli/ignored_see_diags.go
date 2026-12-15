//ff:func feature=cli type=command control=iteration dimension=2
//ff:what ignoredSeeDiags — TGV-039 for every See of a checked document naming a TANGO package that .tgignore left out
package tangocli

import (
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// ignoredSeeDiags reports, per document of docs and per See in it, a See
// path that resolves (against the document's directory) to one of excluded,
// the package directories .tgignore left out of the walk (walkPackages): the
// generated code would import a package `tango gen <dir>` does not generate.
// A See naming a Go package never resolves to one of them. Each points at
// the See's package path (seePathErr).
func ignoredSeeDiags(docs []*ast.Document, excluded map[string]bool) diag.List {
	var diags diag.List
	for _, d := range docs {
		for _, s := range d.Sees {
			if target := filepath.Join(filepath.Dir(d.Path), s.Package); excluded[target] {
				diags = append(diags, seePathErr(d.Path, s, diag.CodeIgnoredPackage,
					"see %q names TANGO package %s, which .tgignore leaves out; tango gen would not generate the package its code imports", s.Alias, target))
			}
		}
	}
	return diags
}
