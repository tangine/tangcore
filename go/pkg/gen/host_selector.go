//ff:func feature=tangdown type=codegen control=sequence
//ff:what hostSelector — the Go selector for an alias-qualified host symbol, first letter upper-cased so it is exported
package gen

import (
	"unicode"
	"unicode/utf8"
)

// hostSelector renders an alias-qualified host reference (`bank`.`withdraw`)
// as the Go selector gen emits: "alias.Name" with the first letter of Name
// upper-cased ("bank.Withdraw"), the alias replaced by its Go import name
// (goImportName: `error` → errorpkg). A See alias is always a different Go package,
// where only exported identifiers are reachable, so a lower-case name could
// never compile — upper-casing it changes no program that could have built,
// and lets documents use the natural lower-case spelling. Names whose first
// letter has no upper case (e.g. Hangul) are left as written.
func hostSelector(alias, name string) string {
	pkg := goImportName(alias)
	r, size := utf8.DecodeRuneInString(name)
	if r == utf8.RuneError {
		return pkg + "." + name
	}
	return pkg + "." + string(unicode.ToUpper(r)) + name[size:]
}
