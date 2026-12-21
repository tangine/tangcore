//ff:func feature=tangdown type=engine control=sequence
//ff:what compileRule — bind a host rule declaration to its resolved predicate function
package eval

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// compileRule binds a tangdown:Rules host declaration to the predicate res
// resolves for its function. A rule without a host function, a missing
// resolver and an unresolved function are compile errors.
func compileRule(rule ast.InlineRule, res Resolver) (evalFunc, error) {
	if rule.Using == nil {
		return nil, fmt.Errorf("rule %q has no host function", rule.Name)
	}
	if res == nil {
		return nil, fmt.Errorf("rule %q: no resolver for host predicate %s.%s", rule.Name, rule.Using.Alias, rule.Using.Name)
	}
	fn, ok := res.Predicate(rule.Using.Alias, rule.Using.Name)
	if !ok {
		return nil, fmt.Errorf("rule %q: unresolved host predicate %s.%s", rule.Name, rule.Using.Alias, rule.Using.Name)
	}
	return func(sc *scope) (float64, any) { return fn(sc.ctx, sc.backing) }, nil
}
