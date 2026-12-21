//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what hasDuplicateNames — check a declaration namespace once for repeated names
package validate

import "github.com/tangine/tangcore/go/internal/check"

// hasDuplicateNames projects declarations to their names for the standard
// rule. The validator owns the source spans and the reporting policy.
func hasDuplicateNames(locs []nameLoc) bool {
	names := make([]string, len(locs))
	for i, loc := range locs {
		names[i] = loc.Name
	}
	return violates(check.CheckingDuplicatenames, map[string]any{"names": names})
}
