//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what CheckPackage — the package check of a directory, returning the documents it read with the diagnostics
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// CheckPackage runs the package check DiagnosePackage describes on directory
// dir and also returns docs, the ASTs of the package's documents that were
// read (file name order; a document that cannot be read or parsed is left out
// and reported in diags). Each AST's Path is dir joined with the file name. A
// directory that cannot be read gives no documents and one TGV-032; a
// directory without TANGDOWN documents gives neither documents nor diagnostics.
// docs is what gen.GeneratePackage takes once diags holds no error. The host
// keys are unknown here (the zero PackageOptions, DiagnosePackageWith).
func CheckPackage(dir string) (docs []*ast.Document, diags diag.List) {
	return checkPackage(dir, PackageOptions{})
}
