//ff:type feature=tango type=model
//ff:what identIndex — document lookups needed to predict the identifiers a generated case builder references
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// identIndex holds the document-wide lookups needed to predict which
// identifiers a generated case builder references: each Definition's `with`
// identifier, each tango:Rules entry by name, and the declared case names.
type identIndex struct {
	defArg map[string]string
	rules  map[string]ast.InlineRule
	cases  map[string]bool
}
