//ff:type feature=tango type=validator
//ff:what aliasSite — one function called through a package alias, with its statement line and owner
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// aliasSite is one place doc calls a function through a See alias: the alias,
// the span of the call (or its statement) and the statement's owner phrase for messages
// (`rule "r"`, `case "c": node "n"`, `provides "e"` ...).
type aliasSite struct {
	Alias string
	At    ast.Span
	Owner string
}
