//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseUsageNames — extracts in/out names from the block-style Usage YAML subset
package gen

import "strings"

// parseUsageNames reads the block-style subset of Usage YAML: `in:` and
// `out:` alone at column 0, each followed by indented `name: type` lines;
// blank lines are ignored. Anything else (flow maps, comments, other keys,
// nested values, quoted names) reports ok false, so the caller skips the
// name checks rather than guess.
func parseUsageNames(s string) (in, out []string, ok bool) {
	var section *[]string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, " \t\r")
		name, isParam := "", false
		if section != nil && strings.HasPrefix(line, " ") {
			name, isParam = usageParamName(line)
		}
		switch {
		case line == "":
		case line == "in:":
			section = &in
		case line == "out:":
			section = &out
		case isParam:
			*section = append(*section, name)
		default:
			return nil, nil, false
		}
	}
	return in, out, true
}
