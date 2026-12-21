//ff:func feature=tangdown type=util control=sequence pattern=recursive
//ff:what matchIgnoreSegments — whether path components match pattern components, recursively (a nil component is "**")
package tgignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.

import "regexp"

// matchIgnoreSegments reports whether parts match segs component by
// component; a nil segment is "**" (matchDoubleStar).
func matchIgnoreSegments(parts []string, segs []*regexp.Regexp) bool {
	if len(segs) == 0 {
		return len(parts) == 0
	}
	if segs[0] == nil {
		return matchDoubleStar(parts, segs[1:])
	}
	if len(parts) == 0 || !segs[0].MatchString(parts[0]) {
		return false
	}
	return matchIgnoreSegments(parts[1:], segs[1:])
}
