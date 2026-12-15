//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkDuplicateRuleNames — reports repeated tango:Rules entry names
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkDuplicateRuleNames reports every tango:Rules entry name declared more
// than once. The gen path already catches these as Go duplicate-identifier
// compile errors, but the eval consumer loads the document without codegen, so
// validate must catch them too.
func checkDuplicateRuleNames(doc *ast.Document) []error {
	locs := make([]nameLoc, len(doc.Rules))
	for i, r := range doc.Rules {
		locs[i] = nameLoc{Name: r.Name, At: orStmt(r.NameSpan, ruleAt(r))}
	}
	return checkDuplicates(doc.Path, "", "Rules entry", locs)
}
