//ff:func feature=tangdown type=engine control=iteration dimension=2
//ff:what resolveRuleSpecs — instantiate rule-owned definition Backing through an optional loader contract
package eval

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func resolveRuleSpecs(doc *ast.Document, res Resolver, lists map[string]tangine.StringListSpec) (map[string]tangine.Backing, error) {
	loader, ok := res.(DefinitionResolver)
	defs := make(map[string]ast.Definition, len(doc.Defs))
	for _, def := range doc.Defs {
		defs[def.Name] = def
	}
	out := make(map[string]tangine.Backing)
	for _, rule := range doc.Rules {
		terms := uniqueTerms(rule.With)
		for _, term := range terms {
			if list, exists := lists[term]; exists {
				out[rule.Name] = append(out[rule.Name], list)
				continue
			}
			def, exists := defs[term]
			if !exists || def.SpecRef == nil || !ok {
				continue
			}
			sp, err := loader.DefinitionSpec(def)
			if err != nil {
				return nil, fmt.Errorf("rule %q definition %q: %w", rule.Name, term, err)
			}
			if sp == nil {
				return nil, fmt.Errorf("rule %q definition %q produced a nil Spec", rule.Name, term)
			}
			out[rule.Name] = append(out[rule.Name], sp)
		}
	}
	return out, nil
}
