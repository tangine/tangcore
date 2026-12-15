//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what hasOnce — reports whether any do statement of a body is guarded by once
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// hasOnce reports whether any statement of execs is a "once" do, which
// needs the tango.OnceDone/OnceMark guard.
func hasOnce(execs []ast.Exec) bool {
	for _, e := range execs {
		if e.Once {
			return true
		}
	}
	return false
}
