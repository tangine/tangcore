//ff:func feature=tangdown type=parser control=selection
//ff:what literalNeedsQuoteKo — report whether a literal value must be double-quoted to re-parse unchanged
package ko

import (
	"strings"
	"unicode"
)

// literalNeedsQuoteKo reports whether the mode-2 renderer must wrap value in
// double quotes so the KO parser reads it back unchanged: an empty value, one
// with blanks, commas, backticks, or control characters, one opening with a
// quote or `[`, a bare particle, the struct keyword 다음(을/를), the 기준 keyword,
// or a value whose end the parser would peel as an attached particle (`VIP와`,
// `마을을`). Quotes are syntax, so quoting never changes the AST.
func literalNeedsQuoteKo(v string) bool {
	switch {
	case v == "", strings.ContainsAny(v, " \t,`"), strings.IndexFunc(v, unicode.IsControl) >= 0:
		return true
	case strings.HasPrefix(v, `"`), strings.HasPrefix(v, "["), koParticles[v]:
		return true
	case v == "다음", v == "다음을", v == "다음를", v == "기준":
		return true
	default:
		return stripAttachedParticleKo(v, "을", "를", true) != v || stripAttachedParticleKo(v, "과", "와", false) != v
	}
}
