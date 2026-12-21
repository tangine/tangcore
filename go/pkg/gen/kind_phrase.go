//ff:func feature=tangdown type=util control=selection
//ff:what kindPhrase — describes a funcKind for an error message
package gen

// kindPhrase describes k for a kind-mismatch message.
func kindPhrase(k funcKind) string {
	switch k {
	case funcKindRule:
		return "a rule function"
	case funcKindDo:
		return "a do function"
	default:
		return "neither a rule nor a do function (its signature matches neither form)"
	}
}
