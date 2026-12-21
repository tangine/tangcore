//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what checkCaseRuleArgs — checks the `{…}` rule arguments of every node of one case (checkRuleArgs)
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkCaseRuleArgs runs checkRuleArgs on the `{…}` arguments of every node of
// c in document order, naming the case and node in the message. Arguments a
// node takes from a same-named tangdown:Rules entry are checked with that entry
// (buildRules).
func checkCaseRuleArgs(c ast.Case) error {
	for _, n := range c.Nodes {
		if err := checkRuleArgs(fmt.Sprintf("case %q node %q", c.Name, n.Name), n.Line, n.Args); err != nil {
			return err
		}
	}
	return nil
}
