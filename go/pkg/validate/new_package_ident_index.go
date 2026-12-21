//ff:func feature=tangdown type=validator control=sequence
//ff:what newPackageIdentIndex — an empty cross-document identifier index
package validate

// newPackageIdentIndex returns an index with no document walked yet.
func newPackageIdentIndex() *packageIdentIndex {
	return &packageIdentIndex{
		decls:    make(map[string]packageIdent),
		imports:  make(map[string]packageIdent),
		reported: make(map[[2]string]bool),
	}
}
