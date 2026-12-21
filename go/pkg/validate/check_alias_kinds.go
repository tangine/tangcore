//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what checkAliasKinds — the package-check alias rules: reference kind against use (TGV-028), qualified checking target and do condition (TGV-009)
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// checkAliasKinds runs the alias rules that need the kind of each See
// reference, which only the package check knows (tangdownCases, see
// DiagnoseInPackage): every alias-qualified checking target
// (checkingAliasKindErrs), every alias-qualified body do condition
// (doCondAliasKindErrs), then every function called through a TANGDOWN-package
// alias (funcAliasKindErrs). A nil tangdownCases is a single-document check,
// which does not look at alias-qualified references, so it reports nothing.
func checkAliasKinds(doc *ast.Document, tangdownCases map[string]map[string]bool) []error {
	if tangdownCases == nil {
		return nil
	}
	errs := checkingAliasKindErrs(doc, tangdownCases)
	errs = append(errs, doCondAliasKindErrs(doc, tangdownCases)...)
	return append(errs, funcAliasKindErrs(doc, tangdownCases)...)
}
