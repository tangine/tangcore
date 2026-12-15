//ff:func feature=tango type=engine control=iteration dimension=1
//ff:what wrapClosuresWithSpecs — wrap each compiled rule as a (ctx, backing) func that merges its rule-owned Backing
package eval

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// wrapClosuresWithSpecs wraps every compiled rule closure with a fresh-scope
// seeder. The rule's derived (rule-owned) Backing are merged with the Backing
// supplied at call time; a merge conflict makes the rule return (-1, err).
func wrapClosuresWithSpecs(rules []ast.InlineRule, compiled map[string]evalFunc, derived map[string]toulmin.Backing) map[string]func(toulmin.Context, toulmin.Backing) (float64, any) {
	out := map[string]func(toulmin.Context, toulmin.Backing) (float64, any){}
	for _, r := range rules {
		ef := compiled[r.Name]
		owned := derived[r.Name]
		out[r.Name] = func(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {
			merged, err := mergeRuleSpecs(owned, backing)
			if err != nil {
				return -1, err
			}
			return ef(newScope(ctx, merged))
		}
	}
	return out
}
