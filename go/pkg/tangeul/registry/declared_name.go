//ff:type feature=tangdown type=model
//ff:what declaredName — one case, definition or rule name a document declares, with its kind and line
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// declaredName is one name a document declares in a package-wide namespace:
// Kind is "case", "definition", "rule" or "endpoint", At the declared name's
// span (the statement's when the name has none; zero when the key is a map key).
type declaredName struct {
	Kind string
	Name string
	At   ast.Span
}
