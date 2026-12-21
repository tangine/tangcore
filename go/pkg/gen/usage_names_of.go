//ff:func feature=tangdown type=analyzer control=sequence
//ff:what usageNamesOf — reads the in/out names of a Usage expression (string literal or + of literals)
package gen

import goast "go/ast"

// usageNamesOf reads the Usage expression's in/out names; ok is false when
// it is not a constant string of literals or not in the supported YAML subset.
func usageNamesOf(e goast.Expr) (in, out []string, ok bool) {
	s, ok := usageString(e)
	if !ok {
		return nil, nil, false
	}
	return parseUsageNames(s)
}
