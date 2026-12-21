//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what doCondAliasKindErrs — every alias-qualified body do condition judged against its reference kind and package cases
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// doCondAliasKindErrs reports, for every provides or internal body do
// statement of doc with an alias-qualified condition case, the violation
// doCondAliasErr finds, in document order.
func doCondAliasKindErrs(doc *ast.Document, tangdownCases map[string]map[string]bool) []error {
	declared := seeAliasSet(doc)
	var errs []error
	for _, o := range bodyExecs(doc) {
		if err := doCondAliasErr(doc.Path, o, declared, tangdownCases); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
