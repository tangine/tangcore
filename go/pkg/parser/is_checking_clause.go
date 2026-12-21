//ff:func feature=tangdown type=parser control=sequence
//ff:what isCheckingClause — report whether text opens with a "checking `case`" clause
package parser

// isCheckingClause reports whether s opens with the keyword "checking"
// followed by a case reference — the node's judgment-composition clause.
func isCheckingClause(s string) bool {
	rest, ok := takeKeyword(s, "checking")
	if !ok {
		return false
	}
	_, _, ok = parseRef(rest)
	return ok
}
