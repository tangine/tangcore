//ff:func feature=tangdown type=util control=selection
//ff:what withIdent — the identifier a `with` term resolves to in generated code
package validate

// withIdent mirrors gen's withArg: a Definition's Spec var or const, else the
// term itself as a local identifier.
func withIdent(term string, idx identIndex) string {
	switch id, ok := idx.defArg[term]; {
	case ok:
		return id
	default:
		return goIdent(term)
	}
}
