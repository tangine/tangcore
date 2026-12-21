//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what globToRegexp — turns one path component's glob (*, ?, [...], \ escapes) into an anchored regexp
//ff:why each component is matched on its own, so *, ? and [...] never cross a /
package tgignore

import (
	"regexp"
	"strings"
)

// globToRegexp translates the glob of one path component, token by token
// (translateGlobToken), into an anchored regexp.
func globToRegexp(glob string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); {
		tok, n, err := translateGlobToken(glob, i)
		if err != nil {
			return nil, err
		}
		b.WriteString(tok)
		i += n
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}
