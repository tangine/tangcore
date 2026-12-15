//ff:func feature=tango type=engine control=iteration dimension=1
//ff:what CompileDocument — materialize definitions, then compile every doc rule with derived rule Backing
package eval

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/materialize"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// CompileDocument compiles a document after eagerly materializing its definitions.
func CompileDocument(doc *ast.Document, opts CompileOptions) (map[string]func(toulmin.Context, toulmin.Backing) (float64, any), error) {
	lists, err := materialize.Lists(doc, opts.Loaders)
	if err != nil {
		return nil, err
	}
	ruleSet := map[string]bool{}
	for _, r := range doc.Rules {
		ruleSet[r.Name] = true
	}
	compiled := map[string]evalFunc{}
	dr := docResolver{host: opts.Resolver, ruleSet: ruleSet, compiled: compiled}
	if err := compileRules(doc.Rules, dr, compiled); err != nil {
		return nil, err
	}
	derived, err := resolveRuleSpecs(doc, opts.Resolver, lists)
	if err != nil {
		return nil, err
	}
	return wrapClosuresWithSpecs(doc.Rules, compiled, derived), nil
}
