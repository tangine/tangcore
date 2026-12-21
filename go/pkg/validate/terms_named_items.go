//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what termsNamedItems — a list of with / grounds terms as namedItems
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// termsNamedItems returns every term in terms as a namedItem of the given
// kind at line.
func termsNamedItems(kind string, terms []string, stmt ast.Span) []namedItem {
	out := make([]namedItem, len(terms))
	for i, t := range terms {
		out[i] = namedItem{kind, t, stmt}
	}
	return out
}
