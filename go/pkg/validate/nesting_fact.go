//ff:type feature=tango type=model
//ff:what nestingFact — one object/array argument value as the nesting rule graph sees it
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// nestingFact is an object or array argument value at Depth (the argument
// block is depth 1, an argument's own value depth 2) inside a container of
// kind Parent.
type nestingFact struct {
	Depth  int
	Parent ast.DoArgKind
	Kind   ast.DoArgKind
}
