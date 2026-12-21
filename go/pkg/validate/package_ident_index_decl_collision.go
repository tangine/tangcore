//ff:func feature=tangdown type=validator control=sequence
//ff:what packageIdentIndex.declCollision — a declaration equal to an earlier document's declaration or import (not a TGV-030 repeat)
package validate

// declCollision returns the collision of the package-level declaration e of
// the document at path with an earlier document's declaration, or else
// import binding, of the same Go identifier — nil when there is none, when
// the identifier is reserved in e's own document (checkPackageIdents reports
// it there), or when both are the same name declared again (isRedeclaration —
// TGV-030's).
func (x *packageIdentIndex) declCollision(path string, reserved map[string]bool, e goIdentEntry) error {
	if reserved[e.Ident] {
		return nil
	}
	prev, ok := x.decls[e.Ident]
	if !ok {
		prev, ok = x.imports[e.Ident]
	}
	if !ok || isRedeclaration(prev.Entry, e) {
		return nil
	}
	return x.report(path, e, prev)
}
