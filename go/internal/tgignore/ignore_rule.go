//ff:type feature=tangdown type=model
//ff:what ignoreRule — one compiled .tgignore pattern (negated, directory-only, one matcher per path component)
package tgignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.

import "regexp"

// ignoreRule is one compiled .tgignore pattern. segs holds one matcher per
// path component; a nil entry stands for "**". Unanchored patterns are
// compiled with a leading "**" so they match at any depth.
type ignoreRule struct {
	negated bool
	dirOnly bool
	segs    []*regexp.Regexp
}
