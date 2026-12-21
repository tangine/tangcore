//ff:func feature=tangdown type=parser control=sequence
//ff:what compileIgnoreRule — compiles one pattern line (! negates, a trailing / is directory-only, a leading or inner / anchors to the root)
package tgignore

// Adapted from github.com/boyter/gocodewalker v1.5.1 go-gitignore (fork of
// github.com/denormal/go-gitignore), MIT License, Copyright (c) 2016 Denormal
// Limited, by way of github.com/park-jun-woo/filefunc internal/walk (commit
// 3bddd32). See NOTICE.

import "strings"

// compileIgnoreRule compiles one pattern line; ok is false for a pattern
// that matches nothing (empty after its markers, or an invalid glob).
func compileIgnoreRule(line string) (ignoreRule, bool) {
	rule := ignoreRule{}
	if strings.HasPrefix(line, "!") {
		rule.negated = true
		line = line[1:]
	}
	if strings.HasSuffix(line, "/") {
		rule.dirOnly = true
		line = strings.TrimSuffix(line, "/")
	}
	anchored := strings.Contains(line, "/")
	line = strings.TrimPrefix(line, "/")
	if line == "" {
		return rule, false
	}

	parts := strings.Split(line, "/")
	if !anchored {
		parts = append([]string{"**"}, parts...)
	}
	segs, ok := compileIgnoreSegments(parts)
	rule.segs = segs
	return rule, ok
}
