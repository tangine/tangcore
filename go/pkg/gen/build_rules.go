//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what buildRules — checks every tangdown:Rules entry: a host function and well-formed `{…}` rule arguments
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// buildRules checks every tangdown:Rules entry in document order. An entry is a
// host rule declaration that renders no code of its own (case nodes call its
// function), but its `{…}` rule arguments, which flow into the nodes, are
// checked (checkRuleArgs). An entry without a host function is an error.
func buildRules(rules []ast.InlineRule) error {
	for _, r := range rules {
		if r.Using == nil {
			return fmt.Errorf("gen: rule %q has no host function", r.Name)
		}
		if err := checkRuleArgs(fmt.Sprintf("rule %q", r.Name), r.Line, r.Args); err != nil {
			return err
		}
	}
	return nil
}
