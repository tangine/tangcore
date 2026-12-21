//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what requireNamedItems — required-field declarations as namedItems
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// requireNamedItems returns every `is required` field as a namedItem.
func requireNamedItems(reqs []ast.Require) []namedItem {
	out := make([]namedItem, len(reqs))
	for i, r := range reqs {
		out[i] = namedItem{"required field", r.Field, orStmt(r.FieldSpan, requireAt(r))}
	}
	return out
}
