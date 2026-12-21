//ff:func feature=tangdown type=util control=selection
//ff:what builderOwnIdent — identifiers already reported as reserved in a case builder (blank, g, tangine, tangdown)
package validate

// builderOwnIdent reports whether v is the blank identifier or one of the
// case builder's own names, which checkCaseLocalIdents already rejects as a
// reserved collision (so nodeShadowErrs does not report them twice).
func builderOwnIdent(v string) bool {
	switch v {
	case "_", "g", "tangine", "tangdown":
		return true
	default:
		return false
	}
}
