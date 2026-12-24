//ff:func feature=tangdown type=util control=sequence
//ff:what errLine — the line number of a violation of path, or 0 when it has none
package validate

import "github.com/tangine/tangcore/go/pkg/diag"

// errLine returns the line of a violation built by errAt for the given path.
// A violation of another path, or an error that carries no diagnostic, sorts
// as line 0.
func errLine(path string, err error) int {
	l, _ := diag.FromError(err)
	if len(l) == 0 || l[0].File != path {
		return 0
	}
	return l[0].Line
}
