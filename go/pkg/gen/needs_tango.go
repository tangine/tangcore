//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what needsTango — reports whether the generated file calls the tango runtime
package gen

import "github.com/toulminhq/tango/go/pkg/ast"

// needsTango reports whether any generated code will call the tango
// runtime: an endpoint's is-required declarations become tango.Required
// checks, and a "once" do in a provides or internal body needs the
// tango.OnceDone/OnceMark guard. Nothing else calls it (cases only judge).
func needsTango(doc *ast.Document) bool {
	for _, ep := range doc.Provides {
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
