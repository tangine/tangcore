//ff:func feature=tangdown type=codegen control=iteration dimension=2
//ff:what needsTangdown — reports whether the generated file calls the tangdown runtime
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// needsTangdown reports whether any generated code will call the tangdown
// runtime: an endpoint's is-required declarations become tangdown.Required
// checks, and a "once" do in a provides or internal body needs the
// tangdown.OnceDone/OnceMark guard. Nothing else calls it (cases only judge).
func needsTangdown(doc *ast.Document) bool {
	for _, s := range doc.Systems {
		if hasOnce(s.Observations) || hasOnce(s.Actions) {
			return true
		}
	}
	for _, ep := range doc.Provides {
		for _, e := range ep.Execs {
			if len(e.Each) > 0 {
				return true
			}
		}
		if len(ep.Requires) > 0 || hasOnce(ep.Execs) {
			return true
		}
	}
	for _, in := range doc.Internals {
		if hasOnce(in.Execs) {
			return true
		}
	}
	return false
}
