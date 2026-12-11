//ff:func feature=tango type=validator control=iteration dimension=3
//ff:what checkWithRefs — verifies with-clause terms name an existing Definitions entry
package validate

import (
	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// checkWithRefs verifies the with terms of every rule and (legacy) case
// node: a term written in a with clause must be defined (undefinedTermGraph,
// TGV-013), and a rule's defined term must produce a Spec (specCapable,
// TGV-014).
func checkWithRefs(doc *ast.Document) []error {
	defs := defNameSet(doc)
	defByName := make(map[string]ast.Definition, len(doc.Defs))
	for _, d := range doc.Defs {
		defByName[d.Name] = d
	}
	var errs []error
	for _, rule := range doc.Rules {
		seen := map[string]bool{}
		for _, term := range rule.With {
			if seen[term] {
				continue
			}
			seen[term] = true
			if violates(undefinedTermGraph(), termFact{Defined: defs[term]}) {
				errs = append(errs, errAt(doc.Path, ruleAt(rule), diag.CodeUndefinedTerm, "rule %q references undefined definition %q", rule.Name, term))
			} else if defs[term] && !specCapable(defByName[term]) {
				errs = append(errs, errAt(doc.Path, ruleAt(rule), diag.CodeTermNotSpec, "rule %q references definition %q that cannot produce a Spec", rule.Name, term))
			}
		}
	}
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			for _, term := range n.With {
				if violates(undefinedTermGraph(), termFact{Defined: defs[term]}) {
					errs = append(errs, errAt(doc.Path, nodeAt(n), diag.CodeUndefinedTerm, "case %q: node %q references undefined term %q", c.Name, n.Name, term))
				}
			}
		}
	}
	return errs
}
