//ff:func feature=check type=util control=sequence
//ff:what isTangdownHeaderVariant — whether a trimmed line is a `#…tangdown:` header spelled other than `## tangdown:`
package check

import "strings"

// isTangdownHeaderVariant reports whether the trimmed line t looks like a tangdown
// section header written in a non-canonical form: any run of '#', optional
// whitespace, then "tangdown" in any letter case, optional whitespace, and ':'
// (`##tangdown:`, `### tangdown:`, `# tangdown:`, `## Tangdown:`, `##  tangdown:`, …). The
// canonical `## tangdown:` form is checked by the caller first. Lines such as
// `#2 note` or `#tag` are not variants.
func isTangdownHeaderVariant(t string) bool {
	rest := strings.TrimLeft(t, "#")
	if len(rest) == len(t) {
		return false
	}
	rest = strings.TrimSpace(rest)
	if len(rest) < len("tangdown") || !strings.EqualFold(rest[:len("tangdown")], "tangdown") {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(rest[len("tangdown"):]), ":")
}
