//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkCycleExit — reject attack cycles without a path to a terminal rule
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// Visit each node once, walking backwards from the terminal rules. A closed
// cycle is unreachable even if the case contains a separate valid claim.
func checkCycleExit(path string, c ast.Case, edges map[string][]string) []error {
	reverse := make(map[string][]string, len(c.Nodes))
	for _, edge := range c.Attacks {
		reverse[edge.Target] = append(reverse[edge.Target], edge.Attacker)
	}
	seen := make(map[string]bool, len(c.Nodes))
	queue := make([]string, 0, len(c.Nodes))
	for _, n := range c.Nodes {
		if len(edges[n.Name]) == 0 {
			seen[n.Name] = true
			queue = append(queue, n.Name)
		}
	}
	if len(queue) != 1 {
		return []error{errAt(path, caseAt(c), diag.CodeCycle, "case %q: cycle permission requires exactly one terminal claim, found %d", c.Name, len(queue))}
	}
	for _, n := range c.Nodes {
		if n.Name == queue[0] && n.Role != ast.GeneralRule {
			return []error{errAt(path, orStmt(n.NameSpan, nodeAt(n)), diag.CodeCycle, "case %q: the terminal claim outside a cycle must be a general rule", c.Name)}
		}
	}
	for head := 0; head < len(queue); head++ {
		for _, name := range reverse[queue[head]] {
			if !seen[name] {
				seen[name] = true
				queue = append(queue, name)
			}
		}
	}
	for _, n := range c.Nodes {
		if !seen[n.Name] {
			return []error{errAt(path, orStmt(n.NameSpan, nodeAt(n)), diag.CodeCycle, "case %q: %q cannot reach a claim outside the attack cycle", c.Name, n.Name)}
		}
	}
	return nil
}
