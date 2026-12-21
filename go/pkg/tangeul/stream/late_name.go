//ff:type feature=tangdown type=model
//ff:what lateName — a node-name reference resolved after the whole stream is read
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// lateName is a deferred name reference: the Edge Id of the referenced node,
// what refers to it (for the error message), and set, which stores the name
// into the AST element once every node is known. Edges may precede the nodes
// they name within a case, so names are filled in after the walk.
type lateName struct {
	tid  tangine.TID
	what string
	set  func(name string)
}
