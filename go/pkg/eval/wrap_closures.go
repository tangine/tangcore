//ff:func feature=tango type=engine control=sequence
//ff:what wrapClosures — wraps each compiled rule as a public (ctx, specs) rule func
package eval

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"github.com/toulminhq/tango/go/pkg/ast"
)

// wrapClosures wraps every compiled rule closure with a fresh-scope seeder,
// producing the public rule-func map keyed by rule name.
func wrapClosures(rules []ast.InlineRule, compiled map[string]evalFunc) map[string]func(toulmin.Context, toulmin.Specs) (float64, any) {
	return wrapClosuresWithSpecs(rules, compiled, nil)
}
