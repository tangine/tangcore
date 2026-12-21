//ff:func feature=tangdown type=parser control=sequence
//ff:what isLevelClause — report whether text is a ", level fail|review" clause
package parser

import "strings"

// isLevelClause reports whether s (leading blanks allowed) is a node's report
// level clause ", level fail" or ", level review" and nothing after it.
func isLevelClause(s string) bool {
	rest, ok := strings.CutPrefix(trimStart(s), ",")
	if !ok {
		return false
	}
	_, tail, err := parseLevelClause(rest, "", 0)
	return err == nil && strings.TrimSpace(tail) == ""
}
