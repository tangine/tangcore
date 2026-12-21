//ff:func feature=tangdown type=validator control=sequence
//ff:what ruleCallAliases — the package alias a tangdown:Rules entry calls through: its uses function
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// ruleCallAliases returns the alias of r's `uses` function, skipping an
// unqualified reference and a rule without a host function.
func ruleCallAliases(r ast.InlineRule) []string {
	if r.Using == nil || r.Using.Alias == "" {
		return nil
	}
	return []string{r.Using.Alias}
}
