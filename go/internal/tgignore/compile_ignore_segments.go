//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what compileIgnoreSegments — compiles a pattern's path components to one regexp each ("**" is nil)
package tgignore

import "regexp"

// compileIgnoreSegments compiles each component of a pattern with
// globToRegexp; a "**" component becomes nil. ok is false when a component
// is an invalid glob.
func compileIgnoreSegments(parts []string) ([]*regexp.Regexp, bool) {
	segs := make([]*regexp.Regexp, 0, len(parts))
	for _, part := range parts {
		if part == "**" {
			segs = append(segs, nil)
			continue
		}
		re, err := globToRegexp(part)
		if err != nil {
			return nil, false
		}
		segs = append(segs, re)
	}
	return segs, true
}
