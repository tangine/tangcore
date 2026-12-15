//ff:type feature=tango type=model
//ff:what argSite — where an argument block is written (path, line, owner prefix, and noun) for its messages
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// argSite locates one argument block for its violation messages: the
// document path and span, the owner prefix (`case "x"`, `provides "x"`,
// `internal line N`, `case "x" node "n"`, `rule "n"`), and the noun of an
// entry ("do argument" or "rule argument").
type argSite struct {
	Path  string
	At    ast.Span
	Owner string
	What  string
}
