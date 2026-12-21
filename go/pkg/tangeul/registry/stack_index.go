//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what stackIndex — the position of a package on the active reference path, -1 when it is not on it
package registry

// stackIndex returns the index of the package with absolute directory abs in
// stack (the active reference path), or -1.
func stackIndex(stack []*tangdownPackage, abs string) int {
	for i, p := range stack {
		if p.Abs == abs {
			return i
		}
	}
	return -1
}
