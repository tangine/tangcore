//ff:type feature=tango type=model
//ff:what namedItem — one name written in a document, with what it names and where
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// namedItem is one name written in a document (a declaration or a function /
// term reference), labelled with what it names, for name-form and
// identifier checks.
type namedItem struct {
	Kind string
	Name string
	At   ast.Span
}
