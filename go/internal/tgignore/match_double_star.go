//ff:func feature=tangdown type=util control=sequence pattern=recursive
//ff:what matchDoubleStar — whether "**" swallowing zero or more components (one or more at the end) lets the rest of the pattern match
//ff:why per git, a/** is everything inside a, not a itself; the original (denormal) also matched a itself, so a/**/ disagreed with git
package tgignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.

import "regexp"

// matchDoubleStar reports whether a "**" followed by rest matches parts: it
// swallows zero or more components before rest, and at the end of the
// pattern one or more.
func matchDoubleStar(parts []string, rest []*regexp.Regexp) bool {
	if len(rest) == 0 {
		return len(parts) > 0
	}
	if matchIgnoreSegments(parts, rest) {
		return true
	}
	return len(parts) > 0 && matchDoubleStar(parts[1:], rest)
}
