//ff:func feature=tangdown type=codegen control=iteration dimension=2
//ff:what collectUsedAliases — scans the whole Document for every See alias actually referenced
package gen

import (
	"slices"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// collectUsedAliases scans the whole Document for every See alias
// actually referenced — by a Definitions SpecRef, a case node's "using"
// or alias-qualified "checking" clause, the function or the alias-qualified
// condition case of a do statement in a provides or internal body, or a
// tangdown:Rules entry's uses function —
// so docImports only imports aliases the generated code really calls.
func collectUsedAliases(doc *ast.Document) map[string]bool {
	used := make(map[string]bool)
	for _, rule := range doc.Rules {
		if rule.Using != nil && rule.Using.Alias != "" {
			used[rule.Using.Alias] = true
		}
	}
	for _, def := range doc.Defs {
		if def.SpecRef != nil && def.SpecRef.Alias != "" {
			used[def.SpecRef.Alias] = true
		}
	}
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Using != nil && n.Using.Alias != "" {
				used[n.Using.Alias] = true
			}
			if n.Checking != nil && n.Checking.Alias != "" {
				used[n.Checking.Alias] = true
			}
		}
	}
	for _, s := range doc.Systems {
		for _, e := range slices.Concat(s.Observations, s.Actions) {
			if e.Func != nil && e.Func.Alias != "" {
				used[e.Func.Alias] = true
			}
		}
	}
	for _, ep := range doc.Provides {
		for _, e := range ep.Execs {
			if e.Func != nil && e.Func.Alias != "" {
				used[e.Func.Alias] = true
			}
			if e.SystemAlias != "" {
				used[e.SystemAlias] = true
			}
			if e.NodeAlias != "" {
				used[e.NodeAlias] = true
			}
		}
	}
	for _, in := range doc.Internals {
		for _, e := range in.Execs {
			if e.Func != nil && e.Func.Alias != "" {
				used[e.Func.Alias] = true
			}
			if e.SystemAlias != "" {
				used[e.SystemAlias] = true
			}
			if e.NodeAlias != "" {
				used[e.NodeAlias] = true
			}
		}
	}
	return used
}
