//ff:func feature=cli type=command control=sequence
//ff:what localeFromHeader — locale pinned by one line if it is a `## tango:` header; error for a malformed one
package tangocli

import (
	"fmt"
	"strings"
)

// localeFromHeader inspects one source line. A canonical `## tango:<Keyword>`
// header yields its keyword's locale (or an unknown-keyword error); a
// near-miss variant of that header (see isTangoHeaderVariant) or one with an
// empty name is a "malformed tango section header" error; any other line
// yields "" with no error.
func localeFromHeader(line string) (string, error) {
	t := strings.TrimSpace(line)
	rest, ok := strings.CutPrefix(t, "## tango:")
	keyword := strings.TrimSpace(rest)
	if (ok && keyword == "") || (!ok && isTangoHeaderVariant(t)) {
		return "", fmt.Errorf("malformed tango section header %q (want `## tango:<Section>`)", t)
	}
	if !ok {
		return "", nil
	}
	return localeOfKeyword(keyword)
}
