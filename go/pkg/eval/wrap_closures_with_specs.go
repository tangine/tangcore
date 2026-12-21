//ff:func feature=tangdown type=engine control=iteration dimension=1
//ff:what wrapClosuresWithSpecs — wrap each compiled rule as a (ctx, backing) func that merges its rule-owned Backing
package eval

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// wrapClosuresWithSpecs wraps every compiled rule closure with a fresh-scope
// seeder. The rule's derived (rule-owned) Backing are merged with the Backing
// supplied at call time; a merge conflict makes the rule return (-1, err).
func wrapClosuresWithSpecs(rules []ast.InlineRule, compiled map[string]evalFunc, derived map[string]tangine.Backing) map[string]func(tangine.Context, tangine.Backing) (float64, any) {
	out := map[string]func(tangine.Context, tangine.Backing) (float64, any){}
	for _, r := range rules {
		ef := compiled[r.Name]
		owned := derived[r.Name]
		out[r.Name] = func(ctx tangine.Context, backing tangine.Backing) (float64, any) {
			merged, err := mergeRuleSpecs(owned, backing)
			if err != nil {
				return -1, err
			}
			return ef(newScope(ctx, merged))
		}
	}
	return out
}
