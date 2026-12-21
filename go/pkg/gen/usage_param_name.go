//ff:func feature=tangdown type=parser control=sequence
//ff:what usageParamName — reads the name of one indented `name: type` Usage line
package gen

import "strings"

// usageParamName returns the name of an indented `name: type` line. A line
// without a colon, with an empty or quoted name, or with an empty type (a
// nested value) is not in the supported subset — except the quoted `in:`
// wildcard `"*"` (or `'*'`, tangine's "any input name"), returned as "*".
func usageParamName(line string) (string, bool) {
	name, typ, found := strings.Cut(strings.TrimSpace(line), ":")
	name = strings.TrimSpace(name)
	if name == `"*"` || name == `'*'` {
		name = "*"
	}
	if !found || name == "" || strings.ContainsAny(name, `"'`) || strings.TrimSpace(typ) == "" {
		return "", false
	}
	return name, true
}
