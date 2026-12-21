//ff:func feature=check type=util control=sequence
//ff:what localeFromHeader — locale pinned by one line if it is a `## tangdown:` header; error for a malformed one
package check

import (
	"fmt"
	"strings"
)

// localeFromHeader inspects one source line. A canonical `## tangdown:<Keyword>`
// header yields its keyword's locale (or an unknown-keyword error); a
// near-miss variant of that header (see isTangdownHeaderVariant) or one with an
// empty name is a "malformed tangdown section header" error; any other line
// yields "" with no error.
func localeFromHeader(line string) (string, error) {
	t := strings.TrimSpace(line)
	rest, ok := strings.CutPrefix(t, "## tangdown:")
	keyword := strings.TrimSpace(rest)
	if (ok && keyword == "") || (!ok && isTangdownHeaderVariant(t)) {
		return "", fmt.Errorf("malformed tangdown section header %q (want `## tangdown:<Section>`)", t)
	}
	if !ok {
		return "", nil
	}
	return localeOfKeyword(keyword)
}
