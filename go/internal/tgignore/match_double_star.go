//ff:func feature=tangdown type=util control=iteration dimension=2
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
	// reachable[i] means the processed prefix can consume i components.
	// The leading ** allows every possible initial prefix.
	reachable := make([]bool, len(parts)+1)
	for i := range reachable {
		reachable[i] = true
	}
	for j, segment := range rest {
		if segment == nil {
			if j == len(rest)-1 {
				for _, ok := range reachable[:len(parts)] {
					if ok {
						return true
					}
				}
				return false
			}
			for i := 1; i <= len(parts); i++ {
				reachable[i] = reachable[i] || reachable[i-1]
			}
			continue
		}
		for i := len(parts); i > 0; i-- {
			reachable[i] = reachable[i-1] && segment.MatchString(parts[i-1])
		}
		reachable[0] = false
	}
	return reachable[len(parts)]
}
