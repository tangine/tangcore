//ff:func feature=tangdown type=validator control=sequence
//ff:what buildConstraintName — whether a Go file name (without .go) ends in a _GOOS, _GOARCH or _GOOS_GOARCH build-constraint suffix
package validate

import "strings"

// buildConstraintName reports whether the go tool reads name (a Go file name
// without .go and without a _test suffix) as build-constrained, the way
// go/build does: the part before the first "_" never counts (`linux.go` is an
// ordinary file), and after it the last element — or the last two — must be a
// known GOOS and/or GOARCH (`x_linux`, `x_amd64`, `x_linux_amd64`).
func buildConstraintName(name string) bool {
	i := strings.Index(name, "_")
	if i < 0 {
		return false
	}
	l := strings.Split(name[i:], "_")
	n := len(l)
	if n >= 2 && knownGOOS[l[n-2]] && knownGOARCH[l[n-1]] {
		return true
	}
	return knownGOOS[l[n-1]] || knownGOARCH[l[n-1]]
}
