//ff:type feature=tangdown type=model
//ff:what identIndex — document lookups needed to predict the identifiers a generated case builder references
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// identIndex holds the document-wide lookups needed to predict which
// identifiers a generated case builder references: each Definition's `with`
// identifier, each tangdown:Rules entry by name, and the declared case names.
type identIndex struct {
	defArg map[string]string
	rules  map[string]ast.InlineRule
	cases  map[string]bool
}
