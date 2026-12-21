//ff:func feature=tangdown type=util control=sequence
//ff:what goIdentExported — converts a tangdown backtick name to an exported PascalCase Go identifier (mirror of gen's; see goIdentMirrorNote)
package validate

import "strings"

// goIdentExported converts a tangdown backtick name to an exported Go
// identifier: every word is capitalized ("make coffee" becomes
// "MakeCoffee").
func goIdentExported(name string) string {
	ident := goIdent(name)
	if ident == "" || ident == "_" {
		return ident
	}
	return strings.ToUpper(ident[:1]) + ident[1:]
}
