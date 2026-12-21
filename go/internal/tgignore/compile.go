//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what Compile — compiles .tgignore pattern lines into Rules, dropping invalid patterns (which, as in git, match nothing)
package tgignore

// Compile compiles pattern lines (Parse) into Rules. An invalid pattern (an
// unterminated "[", a trailing "\") matches nothing in git, so it is left out.
func Compile(lines []string) Rules {
	var rules Rules
	for _, line := range lines {
		rule, ok := compileIgnoreRule(line)
		if !ok {
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}
