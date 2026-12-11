//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what checkGoIdents — rejects names gen would turn into uncompilable Go (nameless, colliding, reserved, shadowing)
package validate

import "github.com/toulminhq/tango/go/pkg/ast"

// checkGoIdents predicts, with gen's own name-to-identifier functions, every
// Go identifier the generated file would contain and rejects the names that
// would make it fail to compile: names with no identifier, collisions at
// package scope, inside a case builder or inside a struct, Go keywords and
// reserved names, shadowed later references, and an unusable package name.
// Passing it is what makes "check ok" imply "gen output builds".
func checkGoIdents(doc *ast.Document, pkgCases map[string]bool) []error {
	errs := checkSubjectPackage(doc)
	errs = append(errs, checkNamelessNames(doc)...)
	errs = append(errs, checkPackageIdents(doc)...)
	errs = append(errs, checkCaseLocalIdents(doc, pkgCases)...)
	return append(errs, checkStructFieldIdents(doc)...)
}
