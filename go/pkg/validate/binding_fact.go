//ff:type feature=tango type=model
//ff:what bindingFact — one case node and whether a same-name rule declaration exists, as the binding rule graph sees it
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// bindingFact is a case node and whether tango:Rules declares a rule of the
// same name.
type bindingFact struct {
	Node     ast.Node
	Declared bool
}
