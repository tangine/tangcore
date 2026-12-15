//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkUsingAliasRefs — verifies a node's using-clause package alias is declared in See
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkUsingAliasRefs verifies that every node's `using <alias>.<name>`
// package alias was declared in the document's tango:See section.
func checkUsingAliasRefs(doc *ast.Document) []error {
	aliases := seeAliasSet(doc)
	var errs []error
	for _, rule := range doc.Rules {
		if rule.Using != nil && rule.Using.Alias != "" && !aliasDeclared(aliases, rule.Using.Alias) {
			errs = append(errs, errAt(doc.Path, orStmt(rule.Using.Span, ruleAt(rule)), diag.CodeUndeclaredAlias, "rule %q uses undeclared package alias %q", rule.Name, rule.Using.Alias))
		}
	}
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Using == nil || n.Using.Alias == "" {
				continue
			}
			if !aliasDeclared(aliases, n.Using.Alias) {
				errs = append(errs, errAt(doc.Path, orStmt(n.Using.Span, nodeAt(n)), diag.CodeUndeclaredAlias, "case %q: node %q uses undeclared package alias %q", c.Name, n.Name, n.Using.Alias))
			}
		}
	}
	return errs
}
