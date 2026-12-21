//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what importName — the Go import name gen binds for a See alias (goIdent(alias) + "pkg" when it is a keyword or predeclared identifier)
package validate

// importName mirrors gen's goImportName: the Go import name of a tangdown:See
// alias is the alias itself, or goIdent(alias) + "pkg" when goIdent(alias) is
// a Go keyword or a Go predeclared identifier (so See `error` is imported as
// errorpkg and does not shadow the predeclared error type).
func importName(alias string) string {
	id := goIdent(alias)
	for _, r := range append(goKeywords(), goPredeclared()...) {
		if id == r {
			return id + "pkg"
		}
	}
	return alias
}
