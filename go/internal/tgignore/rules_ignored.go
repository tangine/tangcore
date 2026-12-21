//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Rules.Ignored — whether a slash-separated path relative to the root is ignored (the last matching pattern wins)
//ff:why a path inside an ignored directory cannot be re-included with ! — Dirs keeps that rule by not descending into an ignored directory
package tgignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.

import "strings"

// Ignored reports whether rel, a slash-separated path relative to the
// directory holding the .tgignore, is ignored: the last pattern that matches
// it decides (a negated one re-includes it); no match is not ignored. isDir
// tells whether rel is a directory (directory-only patterns match only
// those). Ignored judges rel alone, not its parents (Dirs does).
func (r Rules) Ignored(rel string, isDir bool) bool {
	parts := strings.Split(rel, "/")
	for i := len(r) - 1; i >= 0; i-- {
		if matchPattern(r[i], parts, isDir) {
			return !r[i].negated
		}
	}
	return false
}
