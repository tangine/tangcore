//ff:func feature=tangdown type=engine control=sequence
//ff:what wrapClosures — wraps each compiled rule as a public (ctx, backing) rule func
package eval

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// wrapClosures wraps every compiled rule closure with a fresh-scope seeder,
// producing the public rule-func map keyed by rule name.
func wrapClosures(rules []ast.InlineRule, compiled map[string]evalFunc) map[string]func(tangine.Context, tangine.Backing) (float64, any) {
	return wrapClosuresWithSpecs(rules, compiled, nil)
}
