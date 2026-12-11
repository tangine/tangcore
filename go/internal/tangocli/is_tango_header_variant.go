//ff:func feature=cli type=command control=sequence
//ff:what isTangoHeaderVariant — whether a trimmed line is a `#…tango:` header spelled other than `## tango:`
package tangocli

import "strings"

// isTangoHeaderVariant reports whether the trimmed line t looks like a tango
// section header written in a non-canonical form: any run of '#', optional
// whitespace, then "tango" in any letter case, optional whitespace, and ':'
// (`##tango:`, `### tango:`, `# tango:`, `## Tango:`, `##  tango:`, …). The
// canonical `## tango:` form is checked by the caller first. Lines such as
// `#2 note` or `#tag` are not variants.
func isTangoHeaderVariant(t string) bool {
	rest := strings.TrimLeft(t, "#")
	if len(rest) == len(t) {
		return false
	}
	rest = strings.TrimSpace(rest)
	if len(rest) < len("tango") || !strings.EqualFold(rest[:len("tango")], "tango") {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(rest[len("tango"):]), ":")
}
