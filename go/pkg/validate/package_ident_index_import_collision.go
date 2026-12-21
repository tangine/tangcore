//ff:func feature=tangdown type=validator control=sequence
//ff:what packageIdentIndex.importCollision — an import binding equal to an earlier document's package-level declaration
package validate

// importCollision returns the collision of the import binding e of the
// document at path with an earlier document's package-level declaration of
// the same Go identifier, or nil. Two documents importing the same name do not
// collide: an import binds its name in its own file only.
func (x *packageIdentIndex) importCollision(path string, e goIdentEntry) error {
	prev, ok := x.decls[e.Ident]
	if !ok {
		return nil
	}
	return x.report(path, e, prev)
}
