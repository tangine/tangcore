//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what packageIdentIndex.addDoc — reports a document's identifiers colliding with earlier documents' of the package, then records them
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// addDoc checks doc against the documents walked before it and records its
// identifiers: each package-level declaration (packageDeclEntries) that equals
// an earlier document's declaration or import (declCollision), then each
// import binding (docImportEntries) that equals an earlier document's
// declaration (importCollision). A collision inside doc itself is
// checkPackageIdents's, so doc's own reserved identifiers
// (packageReservedEntries) take no part.
func (x *packageIdentIndex) addDoc(doc *ast.Document) []error {
	reserved := make(map[string]bool)
	for _, e := range packageReservedEntries(doc) {
		reserved[e.Ident] = true
	}
	decls, imports := packageDeclEntries(doc), docImportEntries(doc)
	var errs []error
	for _, e := range decls {
		if err := x.declCollision(doc.Path, reserved, e); err != nil {
			errs = append(errs, err)
		}
	}
	for _, e := range imports {
		if err := x.importCollision(doc.Path, e); err != nil {
			errs = append(errs, err)
		}
	}
	x.record(doc.Path, reserved, decls, imports)
	return errs
}
