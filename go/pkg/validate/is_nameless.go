//ff:func feature=tango type=util control=sequence
//ff:what isNameless — reports whether gen turns a tango name into no identifier at all ("_")
package validate

// isNameless reports whether gen.GoIdent drops every rune of name (emoji,
// Hanja, full-width letters, bare jamo...), leaving the blank identifier.
func isNameless(name string) bool {
	return goIdent(name) == "_"
}
