//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what checkRuleArgs — gen-time check of a rule's `{…}` arguments: every number has a Go value
package gen

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// checkRuleArgs returns an error for the first `{…}` rule argument gen cannot
// register: a number with no Go value (oversizedNumber — the argument itself
// or any element/field of its object/array value). A ctx reference, at the top
// or nested, needs no check: it is a toulmin.CtxRef the rule resolves against
// the Context it is evaluated with, although the specs are attached once when
// the package-level case graph is built. owner names the rule in the message
// (e.g. `case "c" node "n"`, `rule "r"`).
func checkRuleArgs(owner string, line int, args []ast.DoArg) error {
	for _, a := range args {
		if n, bad := oversizedNumber(a); bad {
			return fmt.Errorf("gen: %s line %d: rule argument %q: %s", owner, line, a.Name, n)
		}
	}
	return nil
}
