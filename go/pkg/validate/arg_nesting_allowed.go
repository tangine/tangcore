//ff:func feature=tango type=validator control=sequence
//ff:what argNestingAllowed — whether an object/array value may stand at its depth (nestingGraph does not find a violation)
package validate

import "github.com/toulminhq/tango/go/pkg/ast"

// argNestingAllowed reports whether an object or array value of kind may stand
// at depth (the argument block is depth 1, so an argument's own value is depth
// 2) inside a container of kind parent: any object or array at depth 2, and at
// depth 3 only an object that is an element of an array. Nothing deeper. The
// judgment is nestingGraph's.
func argNestingAllowed(depth int, parent, kind ast.DoArgKind) bool {
	return !violates(nestingGraph(), nestingFact{Depth: depth, Parent: parent, Kind: kind})
}
