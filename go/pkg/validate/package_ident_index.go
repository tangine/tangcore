//ff:type feature=tangdown type=model
//ff:what packageIdentIndex — the identifiers earlier documents of a package declared or imported, for the cross-document collision check
package validate

// packageIdentIndex holds, while PackageIdentCollisions walks the documents of
// a package in order, the first package-level declaration (decls — those not
// already reserved in their own document) and the first import binding
// (imports) of each Go identifier among the documents walked so far, and the
// owner pairs already reported, so each colliding pair is reported once.
type packageIdentIndex struct {
	decls    map[string]packageIdent
	imports  map[string]packageIdent
	reported map[[2]string]bool
}
