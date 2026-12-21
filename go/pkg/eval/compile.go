//ff:func feature=tangdown type=engine control=sequence
//ff:what Compile — binds one InlineRule host declaration into a rule-func closure
package eval

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Compile binds a single InlineRule host declaration into a closure with
// the tangine.RuleMeta.Fn signature. The host function is bound to res at
// compile time; an unresolved reference is returned as an error and never becomes a
// runtime lookup.
func Compile(r ast.InlineRule, res Resolver) (func(tangine.Context, tangine.Backing) (float64, any), error) {
	ef, err := compileRule(r, res)
	if err != nil {
		return nil, err
	}
	return func(ctx tangine.Context, backing tangine.Backing) (float64, any) {
		return ef(newScope(ctx, backing))
	}, nil
}
