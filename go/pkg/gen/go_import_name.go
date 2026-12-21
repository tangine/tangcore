//ff:func feature=tangdown type=codegen control=sequence
//ff:what goImportName — the Go import name of a See alias (`<name>pkg` when it would be a Go keyword or predeclared identifier)
package gen

import (
	"go/token"
	"go/types"
)

// goImportName returns the identifier gen binds a See alias's import to, and
// therefore the qualifier of every selector through that alias (do calls, rule
// calls, checking calls, host selectors). An alias whose goIdent is a Go
// keyword (go/token) or a predeclared identifier of the Go universe scope
// (types, true/false/iota, nil, builtin functions incl. any, comparable,
// clear, min, max) cannot name a package, so it is imported as
// goIdent(alias)+"pkg" (`error` → errorpkg); any other alias is used as written.
func goImportName(alias string) string {
	id := goIdent(alias)
	if token.IsKeyword(id) || types.Universe.Lookup(id) != nil {
		return id + "pkg"
	}
	return alias
}
