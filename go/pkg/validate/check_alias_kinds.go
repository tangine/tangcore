//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what checkAliasKinds — the package-check alias rules: reference kind against use (TGV-028), qualified checking target and do condition (TGV-009)
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkAliasKinds runs the alias rules that need the kind of each See
// reference, which only the package check knows (tangoCases, see
// DiagnoseInPackage): every alias-qualified checking target
// (checkingAliasKindErrs), every alias-qualified body do condition
// (doCondAliasKindErrs), then every function called through a TANGO-package
// alias (funcAliasKindErrs). A nil tangoCases is a single-document check,
// which does not look at alias-qualified references, so it reports nothing.
func checkAliasKinds(doc *ast.Document, tangoCases map[string]map[string]bool) []error {
	if tangoCases == nil {
		return nil
	}
	errs := checkingAliasKindErrs(doc, tangoCases)
	errs = append(errs, doCondAliasKindErrs(doc, tangoCases)...)
	return append(errs, funcAliasKindErrs(doc, tangoCases)...)
}
