//ff:func feature=tango type=codegen control=iteration dimension=2
//ff:what needsTango — reports whether the generated file calls the tango runtime
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// needsTango reports whether any generated code will call the tango
// runtime: an endpoint's is-required declarations become tango.Required
// checks, and a "once" do in a provides or internal body needs the
// tango.OnceDone/OnceMark guard. Nothing else calls it (cases only judge).
func needsTango(doc *ast.Document) bool {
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
