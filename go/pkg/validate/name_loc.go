//ff:type feature=tangdown type=model
//ff:what nameLoc — a declared name paired with its source span, for duplicate checks
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// nameLoc pairs a declared name with its source span for duplicate-name
// and cycle-message reporting.
type nameLoc struct {
	Name string
	At   ast.Span
}
