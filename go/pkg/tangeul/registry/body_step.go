//ff:type feature=tango type=model
//ff:what bodyStep — one numbered item of an endpoint or internal body: a required line or a do statement
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// bodyStep is one item of a body in run order: exactly one of Require (a
// `required` line, endpoint bodies only) and Exec (a do statement) is set.
type bodyStep struct {
	Line    int
	Require *ast.Require
	Exec    *ast.Exec
}
