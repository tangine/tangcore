//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkRuleArgs — rule arguments ({…} in a with clause) of case nodes and Rules entries: value checks, and only on a host-function rule
package validate

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkRuleArgs checks the `{…}` rule arguments of every case node (owner
// `case "x" node "n"`) and every tango:Rules entry (owner `rule "n"`) with the
// same value checks as do arguments (argEntriesErrs), and rejects them where no
// host function receives them: on a checking node.
// A node bound to a Rules entry is rejected by checkRuleBindings instead.
func checkRuleArgs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			owner := fmt.Sprintf("case %q node %q", c.Name, n.Name)
			if violates(check.CheckingCheckingarguments, map[string]any{"checking": n.Checking != nil, "arguments": len(n.Args)}) {
				errs = append(errs, errAt(doc.Path, nodeAt(n), diag.CodeRuleArgPlace, "%s: a checking node takes no rule arguments; only a rule with a host function does", owner))
			}
			s := argSite{Path: doc.Path, At: nodeAt(n), Owner: owner, What: "rule argument"}
			errs = append(errs, argEntriesErrs(s, "", ast.ObjectArg, 1, n.Args)...)
		}
	}
	for _, r := range doc.Rules {
		owner := fmt.Sprintf("rule %q", r.Name)
		s := argSite{Path: doc.Path, At: ruleAt(r), Owner: owner, What: "rule argument"}
		errs = append(errs, argEntriesErrs(s, "", ast.ObjectArg, 1, r.Args)...)
	}
	return errs
}
