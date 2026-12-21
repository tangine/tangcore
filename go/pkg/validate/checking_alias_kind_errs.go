//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkingAliasKindErrs — every alias-qualified checking target judged against its reference kind and package cases
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// checkingAliasKindErrs reports, for every case node of doc with an
// alias-qualified `checking` clause, the violation checkingAliasErr finds, in
// document order.
func checkingAliasKindErrs(doc *ast.Document, tangdownCases map[string]map[string]bool) []error {
	declared := seeAliasSet(doc)
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if err := checkingAliasErr(doc.Path, c.Name, n, declared, tangdownCases); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errs
}
