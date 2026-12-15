//ff:func feature=tango type=validator control=sequence
//ff:what aliasDeclared — judge a package reference against the document's See alias set
package validate

import "github.com/toulminhq/tangocore/go/internal/check"

// aliasDeclared asks whether the See set contains the exact alias. The caller
// decides whether a bare reference needs a declaration and where to report it.
func aliasDeclared(aliases map[string]bool, alias string) bool {
	return violates(check.CheckingDeclaredalias, map[string]any{"aliases": aliases, "alias": alias})
}
