//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what checkAliasKinds — the package-check alias rules: reference kind against use (TGV-028), qualified checking target and do condition (TGV-009)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"maps"
	"strings"
)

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
	// Full module references are checked against the compiled provider by gen.CheckFuncs.
	refs := maps.Clone(tangdownCases)
	for _, see := range doc.Sees {
		if first, _, _ := strings.Cut(see.Package, "/"); strings.Contains(first, ".") && !strings.HasPrefix(first, ".") {
			if _, ok := refs[see.Alias]; !ok {
				refs[see.Alias] = nil
			}
		}
	}
	errs := checkingAliasKindErrs(doc, refs)
	errs = append(errs, doCondAliasKindErrs(doc, refs)...)
	return append(errs, funcAliasKindErrs(doc, tangdownCases)...)
}
