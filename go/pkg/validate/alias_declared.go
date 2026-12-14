//ff:func feature=tango type=validator control=sequence
//ff:what aliasDeclared — judge a package reference against the document's See alias set
package validate

import (
	"github.com/toulminhq/tangostd/go/expression"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// aliasDeclared asks whether the See set contains the exact alias. The caller
// decides whether a bare reference needs a declaration and where to report it.
func aliasDeclared(aliases map[string]bool, alias string) bool {
	verdict, _ := expression.HasKey(toulmin.NewContext(), toulmin.Backing{
		toulmin.InSpec{Name: "value", Value: aliases},
		toulmin.InSpec{Name: "key", Value: alias},
	})
	return verdict > 0
}
