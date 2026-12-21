//ff:func feature=tangdown type=util control=sequence
//ff:what goKeywords — the 25 Go keywords, which no generated identifier may be
package validate

// goKeywords returns the Go language keywords; gen's unexported identifiers
// (rules, consts, node variables) must never equal one.
func goKeywords() []string {
	return []string{
		"break", "case", "chan", "const", "continue", "default", "defer", "else",
		"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
		"map", "package", "range", "return", "select", "struct", "switch", "type", "var",
	}
}
