//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what hasDuplicateNames — check a declaration namespace once for repeated names
package validate

import (
	"github.com/toulminhq/tangostd/go/expression"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// hasDuplicateNames projects declarations to their names for the standard
// rule. The validator owns the source spans and the reporting policy.
func hasDuplicateNames(locs []nameLoc) bool {
	names := make([]string, len(locs))
	for i, loc := range locs {
		names[i] = loc.Name
	}
	verdict, _ := expression.HasDuplicates(toulmin.NewContext(), toulmin.Backing{
		toulmin.InSpec{Name: "list", Value: names},
	})
	return verdict > 0
}
