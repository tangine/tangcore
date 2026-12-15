//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkRuleBindings — reject ambiguous rule declarations and case bindings
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func checkRuleBindings(doc *ast.Document) []error {
	rules := make(map[string]ast.InlineRule, len(doc.Rules))
	var errs []error
	for _, rule := range doc.Rules {
		rules[rule.Name] = rule
		if violates(check.CheckingMissinghost, map[string]any{"using": rule.Using != nil}) {
			errs = append(errs, errAt(doc.Path, ruleAt(rule), diag.CodeRuleForm, "rule %q must declare a host function", rule.Name))
		}
	}
	for _, c := range doc.Cases {
		for _, node := range c.Nodes {
			_, declared := rules[node.Name]
			if violates(check.CheckingConflictingbinding, map[string]any{"checking": node.Checking != nil, "declared": declared}) {
				errs = append(errs, errAt(doc.Path, orStmt(node.NameSpan, nodeAt(node)), diag.CodeCheckingVsRule, "case %q: checking node %q conflicts with a rule declaration", c.Name, node.Name))
			}
			if bindingGraph(bindingFact{Node: node, Declared: declared}) {
				errs = append(errs, errAt(doc.Path, orStmt(node.NameSpan, nodeAt(node)), diag.CodeNodeRepeatsRule, "case %q: node %q repeats predicate properties owned by its rule declaration", c.Name, node.Name))
			}
		}
	}
	return errs
}
