//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what checkAttackRefs — verifies don't/do-not target and attacker name registered nodes
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkAttackRefs verifies that every Attack's Target and Attacker name a
// node registered in the same case.
func checkAttackRefs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		nodes := caseNodeSet(c)
		for _, a := range c.Attacks {
			target, source := "don't target", "don't attacker"
			if a.Support {
				target, source = "supports target", "supports source"
			}
			if violates(check.CheckingUnknownreference, map[string]any{"known": nodes[a.Target]}) {
				errs = append(errs, errAt(doc.Path, orStmt(a.TargetSpan, attackAt(a)), diag.CodeEdgeNode, "case %q: %s %q is not a registered node", c.Name, target, a.Target))
			}
			if violates(check.CheckingUnknownreference, map[string]any{"known": nodes[a.Attacker]}) {
				errs = append(errs, errAt(doc.Path, orStmt(a.AttackerSpan, attackAt(a)), diag.CodeEdgeNode, "case %q: %s %q is not a registered node", c.Name, source, a.Attacker))
			}
		}
	}
	return errs
}
