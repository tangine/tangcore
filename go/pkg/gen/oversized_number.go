//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=recursive
//ff:what oversizedNumber — the first number literal in an argument value (nested values included) that has no Go value (int64 range, finite float64)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// oversizedNumber returns the reason for the first number literal of a's value
// — a itself, or any element/field of an object or array, depth first in source
// order — that numberGoExpr cannot turn into a Go value (an integer outside
// int64, a float that is not finite or does not parse), and whether there is
// one.
func oversizedNumber(a ast.DoArg) (string, bool) {
	if a.Kind == ast.NumberArg {
		if _, err := numberGoExpr(a.Value); err != nil {
			return err.Error(), true
		}
		return "", false
	}
	for _, it := range a.Items {
		if n, ok := oversizedNumber(it); ok {
			return n, true
		}
	}
	return "", false
}
