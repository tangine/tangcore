//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what packageIdentIndex.record — remembers a document's declarations (not reserved in it) and import bindings, first one winning
package validate

// record adds the identifiers of the document at path for the documents that
// follow: each declaration whose identifier is not reserved in the document
// itself (a collision checkPackageIdents already reports), and each import
// binding. An identifier an earlier document already holds keeps that one.
func (x *packageIdentIndex) record(path string, reserved map[string]bool, decls, imports []goIdentEntry) {
	for _, e := range decls {
		if _, held := x.decls[e.Ident]; !held && !reserved[e.Ident] {
			x.decls[e.Ident] = packageIdent{Entry: e, Path: path}
		}
	}
	for _, e := range imports {
		if _, held := x.imports[e.Ident]; !held {
			x.imports[e.Ident] = packageIdent{Entry: e, Path: path}
		}
	}
}
