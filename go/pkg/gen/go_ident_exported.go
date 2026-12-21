//ff:func feature=tangdown type=codegen control=sequence
//ff:what goIdentExported — converts a tangdown backtick name to an exported PascalCase Go identifier
package gen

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
