//ff:type feature=tangdown type=model
//ff:what packageIdent — one Go identifier a document of a package declares or imports, with the document path
package validate

// packageIdent is one identifier entry of a document of a TANGDOWN package, as
// the cross-document collision check (packageIdentIndex) records it: the
// entry (identifier, owner, line) and the path of the document it comes from.
type packageIdent struct {
	Entry goIdentEntry
	Path  string
}
