//ff:func feature=tangdown type=util control=sequence
//ff:what matchPattern — whether one rule matches a path's components (a directory-only rule matches directories only)
package tgignore

// matchPattern reports whether rule matches the path components parts.
func matchPattern(rule ignoreRule, parts []string, isDir bool) bool {
	if rule.dirOnly && !isDir {
		return false
	}
	return matchIgnoreSegments(parts, rule.segs)
}
